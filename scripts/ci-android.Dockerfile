# SPDX-License-Identifier: GPL-3.0-or-later
FROM us-docker.pkg.dev/android-cuttlefish-artifacts/cuttlefish-orchestration/cuttlefish-orchestration:stable
RUN apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
    qemu-system-arm ipxe-qemu && rm -rf /var/lib/apt/lists/*
