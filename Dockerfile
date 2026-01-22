FROM golang:1.21-bookworm

# Install raylib dependencies for Linux
RUN apt-get update && apt-get install -y \
    libgl1-mesa-dev \
    libxi-dev \
    libxcursor-dev \
    libxrandr-dev \
    libxinerama-dev \
    libwayland-dev \
    libxkbcommon-dev \
    && rm -rf /var/lib/apt/lists/*

# Set working directory
WORKDIR /workspace

# Copy everything to workspace
COPY . .

# Default to shell
CMD ["/bin/bash"]