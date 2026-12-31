FROM ghcr.io/orange-opensource/hurl:latest

WORKDIR /app

COPY requests.hurl /app/requests.hurl

ENTRYPOINT ["hurl"]

CMD ["--test", "--error-format", "long", "/app/requests.hurl"]