FROM ubuntu:noble-20261214 AS base

RUN apt update
RUN apt install -y curl
COPY ./retrieve /
ENTRYPOINT ["/retrieve"]