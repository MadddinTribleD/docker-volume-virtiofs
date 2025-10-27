#!/bin/bash

docker build -t docker-volume-virtiofs:rootfs .
id=$(docker create docker-volume-virtiofs:rootfs true)

mkdir -p ./myplugin/rootfs
rm -rf ./myplugin/rootfs/*
docker export $id | tar -x -C ./myplugin/rootfs
docker rm -vf "$id"

docker plugin create madddintribled/docker-volume-virtiofs ./myplugin