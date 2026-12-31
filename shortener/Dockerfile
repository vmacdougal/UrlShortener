FROM ubuntu:noble-20261214 AS base

RUN apt update
COPY ./shorten /
ENTRYPOINT ["/shorten"]