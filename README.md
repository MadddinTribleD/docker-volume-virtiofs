# WARNING: This repository is not extensively tested and may not be suitable for production use.

# Docker Volume VirtioFS Plugin

This project is a Docker plugin that provides volume management using VirtioFS for directory
sharing between the host and Docker containers.

## Installation

To install the plugin, run the following commands:

```bash
docker plugin install madddintribled/docker-volume-virtiofs:latest --alias docker-volume-virtiofs
docker plugin enable docker-volume-virtiofs
```

For uninstallation, use:

```bash
# remove all volumes created with the plugin first
# docker volume rm $(docker volume ls -q -f driver=madddintribled/docker-volume-virtiofs:latest)

docker plugin disable docker-volume-virtiofs
docker plugin rm docker-volume-virtiofs
```

## Usage


```bash
docker volume create -d docker-volume-virtiofs myvolume
```

## Development

To build and test the plugin locally, follow these steps:

```bash
# Build the plugin
./build.sh
# enable the plugin
docker plugin enable madddintribled/docker-volume-virtiofs
```

Create volumes like described in the Usage section.

To install a new version you must first disable and remove the existing plugin.
