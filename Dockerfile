# syntax=docker/dockerfile:1

###############################
# 1. Build base (Ubuntu)
###############################
FROM ubuntu:24.04 AS build-base

ENV DEBIAN_FRONTEND=noninteractive

# Retry downloads, so a flapping Launchpad (it returned 503s for hours on 2026-11-23) doesn't fail the build.
RUN echo 'Acquire::Retries "10";' > /etc/apt/apt.conf.d/80-retries

# Give up on an unresponsive server after 10 seconds, so the next mirror is tried quickly.
RUN echo 'Acquire::http::Timeout "10";' > /etc/apt/apt.conf.d/80-timeout

# Fall back to other mirrors, in priority order, when Ubuntu's own servers are down (archive and security were on 2026-12-01).
RUN printf 'http://archive.ubuntu.com/ubuntu/\tpriority:1\nhttp://azure.archive.ubuntu.com/ubuntu/\tpriority:2\nhttp://mirrors.edge.kernel.org/ubuntu/\tpriority:3\n' > /etc/apt/ubuntu-mirrors.txt && \
    sed -i 's#^URIs: http://\(archive\|security\)\.ubuntu\.com/ubuntu/#URIs: mirror+file:/etc/apt/ubuntu-mirrors.txt#' /etc/apt/sources.list.d/ubuntu.sources

# Intel's kobuk-team PPA carries the current Intel media stack; Ubuntu 24.04's is from early 2024.
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates wget && \
    mkdir -p /etc/apt/keyrings && \
    wget -qO /etc/apt/keyrings/kobuk-team-intel-graphics.asc \
        "https://keyserver.ubuntu.com/pks/lookup?op=get&search=0x0C0E6AF955CE463C03FC51574D098D70AFBE5E1F" && \
    echo "deb [signed-by=/etc/apt/keyrings/kobuk-team-intel-graphics.asc] https://ppa.launchpadcontent.net/kobuk-team/intel-graphics/ubuntu noble main" \
        > /etc/apt/sources.list.d/kobuk-team-intel-graphics.list && \
    rm -rf /var/lib/apt/lists/*

# --error-on=any fails here if the PPA's index can't be fetched, rather than apt carrying on without it.
RUN apt-get update --error-on=any && apt-get install -y --no-install-recommends \
    # Core build deps + Go toolchain deps
    ca-certificates \
    git \
    wget \
    build-essential \
    pkg-config \
    cmake \
    meson \
    ninja-build \
    yasm \
    nasm \
    xxd \
    xz-utils \
    tzdata \
    sqlite3 libsqlite3-dev \
    \
    # FFmpeg build dependencies
    # Video codecs
    libx264-dev \
    libvpx-dev \
    libdav1d-dev \
    libmp3lame-dev \
    libopus-dev \
    libvorbis-dev \
    libflac-dev \
    libfdk-aac-dev \
    libass-dev \
    \
    # Intel QSV / VPL (Arc-enabled)
    libvpl-dev \
    libva-dev \
    libva-drm2 \
    libdrm-dev \
    \
    # FFprobe / misc
    zlib1g-dev \
    libbz2-dev \
    libxml2-dev \
    && rm -rf /var/lib/apt/lists/*

# Fail if apt fell back to Ubuntu's older Intel headers (the PPA has renamed packages before).
RUN for p in libvpl-dev libva-dev; do \
        dpkg-query -W -f='${Version}' "$p" | grep -q '~ppa' || { echo "$p is not from the kobuk-team PPA" >&2; exit 1; }; \
    done

# Install Go manually (Ubuntu’s golang-go is too old)
RUN wget https://go.dev/dl/go1.27.4.linux-amd64.tar.gz && \
    tar -C /usr/local -xzf go1.27.4.linux-amd64.tar.gz && \
    rm go1.27.4.linux-amd64.tar.gz

ENV PATH="/usr/local/go/bin:${PATH}"
WORKDIR /build

###############################
# 2. FFmpeg builder
###############################
FROM build-base AS ffmpeg-builder

############ NVENC headers ############
# Pinned: n12.1.14.0 needs host driver 530.41+, so NVENC works with Debian 12 and 13's own drivers (535, 550).
# Newer headers raise that minimum (n12.2 550+, n13.0 570+, n13.1 610+) for NVENC options Metarr doesn't use.
RUN git clone --depth 1 --branch n12.1.14.0 https://github.com/FFmpeg/nv-codec-headers.git /tmp/nv && \
    make -C /tmp/nv install && rm -rf /tmp/nv

############ Build SVT-AV1 ############
# Builds the newest release tag (vX.Y.Z), skipping release candidates.
RUN set -e && \
    SVTAV1_REF="$(git ls-remote --tags --refs https://gitlab.com/AOMediaCodec/SVT-AV1.git 'v*' | sed 's#.*/##' | grep -E '^v[0-9]+(\.[0-9]+)+$' | sort -V | tail -1)" && \
    echo "Building SVT-AV1 $SVTAV1_REF" && \
    git clone --depth 1 --branch "$SVTAV1_REF" https://gitlab.com/AOMediaCodec/SVT-AV1.git /tmp/svtav1 && \
    cd /tmp/svtav1 && mkdir build && cd build && \
    cmake -G Ninja -DCMAKE_BUILD_TYPE=Release .. && \
    ninja -j"$(nproc)" && ninja install && ldconfig && \
    rm -rf /tmp/svtav1

############ Build libvmaf ############
# Ubuntu 24.04 has no libvmaf, so build the newest release tag (vX.Y.Z), skipping release candidates.
# xxd builds its VMAF models into the library, which FFmpeg's libvmaf filter names by version.
RUN set -e && \
    VMAF_REF="$(git ls-remote --tags --refs https://github.com/Netflix/vmaf.git 'v*' | sed 's#.*/##' | grep -E '^v[0-9]+(\.[0-9]+)+$' | sort -V | tail -1)" && \
    echo "Building libvmaf $VMAF_REF" && \
    git clone --depth 1 --branch "$VMAF_REF" https://github.com/Netflix/vmaf.git /tmp/vmaf && \
    meson setup /tmp/vmaf/build /tmp/vmaf/libvmaf --buildtype=release --prefix=/usr/local --libdir=lib \
        -Ddefault_library=shared -Denable_tests=false -Denable_docs=false -Denable_tools=false && \
    ninja -C /tmp/vmaf/build -j"$(nproc)" && ninja -C /tmp/vmaf/build install && ldconfig && \
    rm -rf /tmp/vmaf

############ Build x265 ############
# Ubuntu's libx265 3.5 segfaults in B-frame rate control, so build the newest release tag (X.Y[.Z]), skipping release candidates.
# Multilib build: the 10 and 12-bit encoders are linked into the 8-bit shared library, matching Ubuntu's package.
RUN set -e && \
    X265_REF="$(git ls-remote --tags --refs https://bitbucket.org/multicoreware/x265_git.git | sed 's#.*/##' | grep -E '^[0-9]+(\.[0-9]+)+$' | sort -V | tail -1)" && \
    echo "Building x265 $X265_REF" && \
    git clone --depth 1 --branch "$X265_REF" https://bitbucket.org/multicoreware/x265_git.git /tmp/x265 && \
    cd /tmp/x265 && mkdir -p build/8bit && \
    cmake -S source -B build/12bit -DCMAKE_BUILD_TYPE=Release -DHIGH_BIT_DEPTH=ON -DMAIN12=ON -DEXPORT_C_API=OFF -DENABLE_SHARED=OFF -DENABLE_CLI=OFF && \
    make -C build/12bit -j"$(nproc)" && \
    cmake -S source -B build/10bit -DCMAKE_BUILD_TYPE=Release -DHIGH_BIT_DEPTH=ON -DEXPORT_C_API=OFF -DENABLE_SHARED=OFF -DENABLE_CLI=OFF && \
    make -C build/10bit -j"$(nproc)" && \
    cp build/12bit/libx265.a build/8bit/libx265_main12.a && \
    cp build/10bit/libx265.a build/8bit/libx265_main10.a && \
    cmake -S source -B build/8bit -DCMAKE_BUILD_TYPE=Release -DEXTRA_LIB="x265_main10.a;x265_main12.a" -DEXTRA_LINK_FLAGS=-L. -DLINKED_10BIT=ON -DLINKED_12BIT=ON -DENABLE_CLI=OFF && \
    make -C build/8bit -j"$(nproc)" && make -C build/8bit install && ldconfig && \
    rm -rf /tmp/x265

############ Build FFmpeg from source ############
# Builds the newest release tag (nX.Y[.Z]), skipping -dev snapshots.
RUN set -e && \
    rm -rf /ffmpeg && \
    FFMPEG_REF="$(git ls-remote --tags --refs https://git.ffmpeg.org/ffmpeg.git 'n*' | sed 's#.*/##' | grep -E '^n[0-9]+(\.[0-9]+)+$' | sort -V | tail -1)" && \
    echo "Building FFmpeg $FFMPEG_REF" && \
    git clone --depth 1 --branch "$FFMPEG_REF" https://git.ffmpeg.org/ffmpeg.git /ffmpeg && \
    cd /ffmpeg && \
    PKG_CONFIG_PATH="/usr/lib/pkgconfig:/usr/local/lib/pkgconfig" ./configure \
        --prefix=/usr/local \
        --bindir=/usr/local/bin \
        --enable-gpl \
        --enable-nonfree \
        --enable-shared \
        --disable-static \
        --disable-debug \
        \
        --enable-libx264 \
        --enable-libx265 \
        --enable-libvpx \
        --enable-libsvtav1 \
        --enable-libdav1d \
        \
        --enable-libmp3lame \
        --enable-libopus \
        --enable-libvorbis \
        --enable-libfdk-aac \
        --enable-libass \
        \
        --enable-libvmaf \
        \
        --enable-vaapi \
        --enable-libdrm \
        --enable-libvpl \
        \
        --enable-nvenc \
        --enable-nvdec \
    && make -j"$(nproc)" \
    && make install \
    \
    # In case ffmpeg/ffprobe are built as *_g, normalize names
    && if [ -f /usr/local/bin/ffmpeg_g ]; then mv /usr/local/bin/ffmpeg_g /usr/local/bin/ffmpeg; fi \
    && if [ -f /usr/local/bin/ffprobe_g ]; then mv /usr/local/bin/ffprobe_g /usr/local/bin/ffprobe; fi \
    \
    # Verify installation (fail early if missing)
    && ls -la /usr/local/bin \
    && test -f /usr/local/bin/ffmpeg \
    && test -f /usr/local/bin/ffprobe \
    \
    # Strip (optional) and refresh ld cache
    && strip /usr/local/bin/ffmpeg /usr/local/bin/ffprobe || true \
    && find /usr/local/lib -name "*.so" -exec strip --strip-unneeded {} + \; || true \
    && ldconfig

# Extra hard fail if somehow broken in a later cached layer
RUN ls -la /usr/local/bin
RUN test -f /usr/local/bin/ffmpeg
RUN test -f /usr/local/bin/ffprobe

# Fail if libvmaf was built without the models Metarr's VMAF check uses (xxd missing leaves them out).
RUN for model in vmaf_v0.6.1 vmaf_4k_v0.6.1; do \
        ffmpeg -hide_banner -loglevel error -f lavfi -i testsrc2=s=64x64:d=0.2 -f lavfi -i testsrc2=s=64x64:d=0.2 \
            -lavfi "[0:v][1:v]libvmaf=model=version=$model" -f null - || { echo "libvmaf has no built-in $model model" >&2; exit 1; }; \
    done

###############################
# 3. Go builder
###############################
# Separate from the FFmpeg builder so both build at the same time.
FROM build-base AS go-builder

############ Build Tubarr ############
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=1 GOOS=linux go build -a -ldflags="-w -s" \
    -o tubarr ./cmd/tubarr

############ Build Metarr ############
ARG METARR_REF=main
RUN git clone --depth 1 --branch "$METARR_REF" https://github.com/TubarrApp/Metarr.git /build/metarr-src && \
    cd /build/metarr-src && \
    go mod download && \
    # Tubarr and Metarr share the operation grammar in gocommon, so they must pin the same version.
    tubarr_gocommon="$(cd /build && go list -m -f '{{.Version}}' github.com/TubarrApp/gocommon)" && \
    metarr_gocommon="$(go list -m -f '{{.Version}}' github.com/TubarrApp/gocommon)" && \
    if [ "$tubarr_gocommon" != "$metarr_gocommon" ]; then \
        echo "gocommon versions differ: Tubarr $tubarr_gocommon, Metarr $metarr_gocommon (METARR_REF=$METARR_REF)" >&2; exit 1; \
    fi && \
    CGO_ENABLED=1 GOOS=linux go build -a -ldflags="-w -s" \
        -o /build/metarr ./cmd/metarr

###############################
# 4. Runtime Stage (Ubuntu)
###############################
FROM ubuntu:24.04

ENV DEBIAN_FRONTEND=noninteractive

# Retry downloads, time out unresponsive servers and fall back to other mirrors as in the build stage, set here rather than copied so this stage needn't wait for that one.
RUN echo 'Acquire::Retries "10";' > /etc/apt/apt.conf.d/80-retries
RUN echo 'Acquire::http::Timeout "10";' > /etc/apt/apt.conf.d/80-timeout
RUN printf 'http://archive.ubuntu.com/ubuntu/\tpriority:1\nhttp://azure.archive.ubuntu.com/ubuntu/\tpriority:2\nhttp://mirrors.edge.kernel.org/ubuntu/\tpriority:3\n' > /etc/apt/ubuntu-mirrors.txt && \
    sed -i 's#^URIs: http://\(archive\|security\)\.ubuntu\.com/ubuntu/#URIs: mirror+file:/etc/apt/ubuntu-mirrors.txt#' /etc/apt/sources.list.d/ubuntu.sources

# Same Intel PPA as the build stage, so the runtime libraries match the headers FFmpeg was built against.
# ca-certificates goes in first, as apt needs it to reach the PPA over HTTPS.
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates && rm -rf /var/lib/apt/lists/*
COPY --from=build-base /etc/apt/keyrings/kobuk-team-intel-graphics.asc /etc/apt/keyrings/
COPY --from=build-base /etc/apt/sources.list.d/kobuk-team-intel-graphics.list /etc/apt/sources.list.d/

RUN apt-get update --error-on=any && apt-get install -y --no-install-recommends \
    # External downloaders for yt-dlp (ffmpeg is built above, httpie is installed below)
    aria2 \
    axel \
    curl \
    # Core utilities
    ca-certificates \
    python3 python3-pip python3-venv \
    sqlite3 \
    gosu \
    tini \
    tzdata \
    unzip \
    wget \
    xz-utils \
    # Runtime libraries matching FFmpeg build extras
    # Audio codecs
    libmp3lame0 \
    libopus0 \
    libvorbis0a \
    libvorbisenc2 \
    libfdk-aac2 \
    libflac12 \
    \
    # Video codecs
    libx264-164 \
    libvpx9 \
    libdav1d7 \
    \
    # Subtitle / text rendering (required by libass)
    libass9 \
    libfreetype6 \
    libfribidi0 \
    libharfbuzz0b \
    libfontconfig1 \
    \
    # Compression and misc libs needed by ffprobe
    zlib1g \
    libbz2-1.0 \
    libxml2 \
    # Intel QSV / VAAPI runtime stack
    intel-media-va-driver-non-free \
    libigdgmm12 \
    libvpl2 \
    libva2 \
    libva-drm2 \
    mesa-va-drivers \
    libdrm2 \
    libmfx-gen1.2 \
    # Media SDK runtime: the VPL dispatcher uses it for QSV on Broadwell to Ice Lake iGPUs, which libmfx-gen1.2 doesn't cover
    libmfx1 \
    # Legacy VAAPI driver for Intel iGPUs before Broadwell, and Bay Trail and Braswell, which the iHD driver doesn't cover
    i965-va-driver-shaders \
    # Cleanup
    && rm -rf /var/lib/apt/lists/*

# Fail if apt fell back to Ubuntu's older Intel packages (the PPA has renamed packages before).
RUN for p in intel-media-va-driver-non-free libmfx-gen1.2 libvpl2 libva2 libva-drm2 libigdgmm12; do \
        dpkg-query -W -f='${Version}' "$p" | grep -q '~ppa' || { echo "$p is not from the kobuk-team PPA" >&2; exit 1; }; \
    done

# The NVIDIA Container Toolkit mounts the host driver's NVENC/NVDEC libraries when the video capability is requested.
ENV NVIDIA_DRIVER_CAPABILITIES=compute,video,utility

# Fix /tmp permissions for non-root usage
RUN chmod 1777 /tmp

######## Install FFmpeg runtime ########
COPY --from=ffmpeg-builder /usr/local/bin/ffmpeg /usr/local/bin/ffmpeg
COPY --from=ffmpeg-builder /usr/local/bin/ffprobe /usr/local/bin/ffprobe
COPY --from=ffmpeg-builder /usr/local/lib/ /usr/local/lib/
RUN ldconfig

######## Install yt-dlp (nightly) with a compatible curl_cffi ########
# The curl-cffi extra installs the newest stable curl_cffi in yt-dlp's supported range, so the two can't drift apart.
# Then yt-dlp alone is moved to its nightly build ('--pre' would otherwise take beta dependencies too).
RUN pip3 install --root-user-action=ignore --no-cache-dir --break-system-packages -U "yt-dlp[default,curl-cffi]" \
    && pip3 install --root-user-action=ignore --no-cache-dir --break-system-packages -U --pre --no-deps yt-dlp

######## Install HTTPie (external downloader) in its own venv ########
# Isolated from the system Python packages that yt-dlp and the auto-updater upgrade, so their urllib3/requests versions can't break it.
RUN python3 -m venv /opt/httpie \
    && /opt/httpie/bin/pip install --no-cache-dir httpie \
    && ln -s /opt/httpie/bin/http /usr/local/bin/http \
    && http --version

######## Install Deno globally ########
RUN wget -O /tmp/deno.zip \
        https://github.com/denoland/deno/releases/latest/download/deno-x86_64-unknown-linux-gnu.zip && \
    unzip -o /tmp/deno.zip -d /usr/local/bin && \
    chmod +x /usr/local/bin/deno && \
    ln -sf /usr/local/bin/deno /usr/bin/deno && \
    rm /tmp/deno.zip

######## Copy Tubarr + Metarr ########
COPY --from=go-builder /build/tubarr /app/tubarr
COPY --from=go-builder /build/metarr /usr/local/bin/metarr

######## Auto-updater ########
# Updates yt-dlp and curl_cffi together at start and every 6 hours, once Tubarr is idle.
COPY auto-updater.sh /usr/local/bin/auto-updater
RUN chmod +x /usr/local/bin/auto-updater

######## App files ########
WORKDIR /app
COPY --from=go-builder /build/web /app/web
COPY docker-entrypoint.sh /usr/local/bin/docker-entrypoint.sh
RUN chmod +x /usr/local/bin/docker-entrypoint.sh

######## Cleanup ########
# Delete unnecessary elements
RUN apt-get autoremove -y && \
    rm -rf /root/.cache
RUN rm -rf /usr/share/man/* /usr/share/doc/* /usr/share/local/* || true
RUN find /usr/share/locale -mindepth 1 -maxdepth 1 ! -name "en" -exec rm -rf {} +
RUN rm -rf /var/lib/apt/lists/* /var/cache/apt/* /var/cache/debconf/*-old
RUN rm -rf /usr/share/icons /usr/share/pixmaps
RUN rm -rf /usr/share/info /usr/share/lintian /usr/share/linda
RUN rm -rf /usr/lib/python3*/test
RUN rm -rf /usr/share/perl* /usr/lib/perl*
RUN rm -rf /usr/share/ruby /usr/lib/ruby

######## User Logic ########
RUN userdel -r ubuntu 2>/dev/null || true && \
    groupadd -g 1000 tubarr && \
    useradd -u 1000 -g tubarr -d /home/tubarr -s /bin/bash -m tubarr

RUN mkdir -p /home/tubarr/.tubarr /downloads /metadata && \
    chown -R tubarr:tubarr /home/tubarr /downloads /metadata

ENV PUID=1000 PGID=1000
ENV HOME=/home/tubarr
ENV TZ=UTC
ENV PATH="/usr/local/bin:${PATH}"
# Listen on all addresses in the container, so the published port reaches it. Override with TUBARR_WEB_ADDRESS.
ENV TUBARR_WEB_ADDRESS=:8827

EXPOSE 8827
VOLUME ["/home/tubarr/.tubarr", "/downloads", "/metadata"]

# Tubarr writes the URL it serves on to the temp file at startup. Certificates aren't checked, as most are self-signed.
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider --no-check-certificate "$(cat "${TMPDIR:-/tmp}/tubarr-web-url")/health" || exit 1

# tini runs as PID 1, reaping processes orphaned by yt-dlp, ffmpeg and the external downloaders.
ENTRYPOINT ["/usr/bin/tini", "--", "/usr/local/bin/docker-entrypoint.sh"]