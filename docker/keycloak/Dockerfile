FROM quay.io/keycloak/keycloak:latest

# Keycloak's default HTTP port
EXPOSE 8080

# realms and users live here; mount a volume on it so data survives container removal
VOLUME /opt/keycloak/data

# dev mode: local testing only (HTTP, no hostname setup)
ENTRYPOINT ["/opt/keycloak/bin/kc.sh"]
CMD ["start-dev"]
