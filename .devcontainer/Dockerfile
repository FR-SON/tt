FROM golang:1.24.3-bookworm

# Install system dependencies
RUN apt-get update && export DEBIAN_FRONTEND=noninteractive \
    && apt-get -y install --no-install-recommends \
    sqlite3 \
    make \
    git \
    ca-certificates \
    curl \
    wget \
    vim \
    less \
    zsh \
    && apt-get autoremove -y && apt-get clean -y && rm -rf /var/lib/apt/lists/*

# Create a non-root user
# Note: 'vscode' is a dev container convention (not VS Code-specific)
# This username is used by Zed, VS Code, and other dev container tools
ARG USERNAME=vscode
ARG USER_UID=1000
ARG USER_GID=$USER_UID

RUN groupadd --gid $USER_GID $USERNAME \
    && useradd --uid $USER_UID --gid $USER_GID -m $USERNAME \
    && apt-get update \
    && apt-get install -y sudo \
    && echo $USERNAME ALL=\(root\) NOPASSWD:ALL > /etc/sudoers.d/$USERNAME \
    && chmod 0440 /etc/sudoers.d/$USERNAME

# Install Oh My Zsh for the user
USER $USERNAME
RUN sh -c "$(curl -fsSL https://raw.githubusercontent.com/ohmyzsh/ohmyzsh/master/tools/install.sh)" "" --unattended
RUN echo 'export PATH=$PATH:/go/bin:$HOME/go/bin' >> ~/.zshrc

# Set up Go environment
ENV GOPATH=/go
ENV PATH=$PATH:/go/bin
ENV CGO_ENABLED=1

# Switch back to root for remaining setup
USER root

# Install Go tools with versions compatible with Go 1.24.3
# Using specific versions instead of @latest to ensure compatibility
RUN go install golang.org/x/tools/gopls@v0.17.0 \
    && go install github.com/go-delve/delve/cmd/dlv@v1.24.0 \
    && go install honnef.co/go/tools/cmd/staticcheck@v0.5.1 \
    && go install golang.org/x/tools/cmd/goimports@v0.28.0

# Fix permissions for Go module cache so vscode user can write
RUN chown -R $USERNAME:$USERNAME /go/pkg

# Set the default user
USER $USERNAME

WORKDIR /workspace

# Set zsh as default shell
ENV SHELL=/usr/bin/zsh

# Keep container running - use sleep infinity which is simpler and more reliable
CMD ["sleep", "infinity"]
