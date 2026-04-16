FROM andrius/asterisk:latest

# Switch to root to install packages
USER root

# Install core sound files
RUN apt-get update && \
    apt-get install -y \
        asterisk-core-sounds-en-wav \
        asterisk-core-sounds-en-gsm \
        asterisk-extra-sounds-en-wav \
        asterisk-extra-sounds-en-gsm && \
    apt-get clean

# Switch back to asterisk user
USER asterisk

# Ensure proper permissions
RUN sudo chown -R asterisk:asterisk /var/lib/asterisk/sounds 2>/dev/null || true
