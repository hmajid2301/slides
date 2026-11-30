FROM ghcr.io/static-web-server/static-web-server:2.44.2-alpine
COPY sws.toml /etc/sws.toml
COPY public /srv/slides
EXPOSE 8080
CMD ["static-web-server", "--config-file", "/etc/sws.toml"]
