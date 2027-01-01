FROM ubuntu:noble-20261214 AS base

RUN apt update
RUN apt install -y curl

COPY ./shorten /

RUN mkdir -p /db/migrate
COPY ./db/migrate/* /db/migrate
ENTRYPOINT ["/shorten"]