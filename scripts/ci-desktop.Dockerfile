# SPDX-License-Identifier: GPL-3.0-or-later
ARG UBUNTU
FROM ubuntu:${UBUNTU}
RUN apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
    ca-certificates gcc libc6-dev xvfb xauth sway wayland-utils jq \
    mesa-vulkan-drivers vulkan-validationlayers glslc spirv-tools glslang-tools \
    libegl1 libegl-mesa0 libgles2 libgl1-mesa-dri && rm -rf /var/lib/apt/lists/*
ENV PATH="/usr/local/go/bin:${PATH}" HOME=/cache
WORKDIR /src
CMD ["scripts/virtual-desktop", "-race"]
