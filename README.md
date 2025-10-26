# Docker Volume VirtioFS Plugin

This project is a Docker plugin that provides volume management using VirtioFS for directory
sharing between the host and Docker containers.

## Installation

```bash
docker plugin install madddintribled/docker-volume-virtiofs:latest --alias docker-volume-virtiofs
docker plugin enable docker-volume-virtiofs
```

## Usage

```bash
docker volume create -d docker-volume-virtiofs myvolume
```
