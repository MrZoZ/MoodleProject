FROM mongo:8

# pull in Ubuntu security patches released after the base image was built
RUN apt-get update \
    && apt-get upgrade -y --no-install-recommends \
    && rm -rf /var/lib/apt/lists/*

# MongoDB's default port
EXPOSE 27017

# data lives here; mount a volume on it so data survives container removal
VOLUME /data/db
