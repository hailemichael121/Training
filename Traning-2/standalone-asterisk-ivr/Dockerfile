FROM andrius/asterisk:latest

USER root

# Install additional utilities
RUN apt-get update && apt-get install -y \
    curl \
    vim \
    sox \
    && rm -rf /var/lib/apt/lists/*

# Create directories with proper permissions
RUN mkdir -p /var/lib/asterisk/sounds/en \
    /var/lib/asterisk/sounds/es \
    /var/lib/asterisk/sounds/fr \
    /var/lib/asterisk/moh \
    /var/log/asterisk \
    /var/run/asterisk \
    /var/spool/asterisk

# Copy configuration and sounds
COPY config/ /etc/asterisk/
COPY sounds/ /var/lib/asterisk/sounds/

# Set proper ownership (use asterisk user which exists in the base image)
RUN chown -R asterisk:asterisk /etc/asterisk \
    /var/lib/asterisk \
    /var/log/asterisk \
    /var/run/asterisk \
    /var/spool/asterisk

# Switch to asterisk user
USER asterisk

EXPOSE 5060 5060/udp 8088 8089 5038 10000-10100/udp

CMD ["asterisk", "-f"]
