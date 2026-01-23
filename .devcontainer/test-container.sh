#!/bin/bash
set -e

echo "======================================"
echo "Dev Container Test Script"
echo "======================================"
echo ""

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Check if Docker is running
echo "Checking Docker..."
if ! docker info > /dev/null 2>&1; then
    echo -e "${RED}✗ Docker is not running${NC}"
    echo "Please start Docker Desktop and try again."
    exit 1
fi
echo -e "${GREEN}✓ Docker is running${NC}"
echo ""

# Clean up old containers
echo "Cleaning up old containers..."
OLD_CONTAINERS=$(docker ps -a --filter "label=devcontainer.local_folder" --format "{{.ID}}" | head -5)
if [ ! -z "$OLD_CONTAINERS" ]; then
    echo "Found old dev containers:"
    docker ps -a --filter "label=devcontainer.local_folder" --format "table {{.ID}}\t{{.Status}}\t{{.Names}}"
    echo ""
    read -p "Remove them? (y/N) " -n 1 -r
    echo ""
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        echo "$OLD_CONTAINERS" | xargs docker rm -f
        echo -e "${GREEN}✓ Cleaned up old containers${NC}"
    fi
else
    echo "No old containers found."
fi
echo ""

# Remove any existing test container
docker rm -f timetracking-dev-test 2>/dev/null || true

# Build the container
echo "Building container..."
docker build -t timetracking-dev-test -f .devcontainer/Dockerfile .
if [ $? -eq 0 ]; then
    echo -e "${GREEN}✓ Build successful${NC}"
else
    echo -e "${RED}✗ Build failed${NC}"
    exit 1
fi
echo ""

# Run the container
echo "Starting container..."
docker run -d \
    -v "$(pwd)":/workspace \
    -v ~/.ssh:/home/vscode/.ssh:ro \
    -v ~/.gitconfig:/home/vscode/.gitconfig:ro \
    -w /workspace \
    -e GOPATH=/go \
    -e CGO_ENABLED=1 \
    -e TERM=xterm-256color \
    --name timetracking-dev-test \
    timetracking-dev-test > /dev/null

if [ $? -eq 0 ]; then
    echo -e "${GREEN}✓ Container created${NC}"
else
    echo -e "${RED}✗ Failed to start container${NC}"
    exit 1
fi

# Wait a moment for container to fully start
sleep 3

# Check if container is still running
if docker ps --filter "name=timetracking-dev-test" --format "{{.Names}}" | grep -q "timetracking-dev-test"; then
    CONTAINER_ID=$(docker ps --filter "name=timetracking-dev-test" --format "{{.ID}}")
    echo -e "${GREEN}✓ Container is running (ID: $CONTAINER_ID)${NC}"
else
    echo -e "${RED}✗ Container exited immediately${NC}"
    echo ""
    echo "Container logs:"
    docker logs timetracking-dev-test
    echo ""
    echo "Cleaning up..."
    docker rm -f timetracking-dev-test 2>/dev/null || true
    exit 1
fi
echo ""

# Test basic commands
echo "Testing basic commands..."
echo ""

echo "1. Checking Go version:"
docker exec timetracking-dev-test go version
echo ""

echo "2. Checking user:"
docker exec timetracking-dev-test whoami
echo ""

echo "3. Checking workspace:"
docker exec timetracking-dev-test pwd
docker exec timetracking-dev-test ls -la
echo ""

echo "4. Checking Go tools:"
docker exec timetracking-dev-test which gopls
docker exec timetracking-dev-test which dlv
docker exec timetracking-dev-test which staticcheck
echo ""

echo "5. Downloading Go modules:"
docker exec timetracking-dev-test go mod download
echo ""

echo "6. Building project:"
docker exec timetracking-dev-test make dev
echo ""

echo "7. Running tests:"
docker exec timetracking-dev-test make test
echo ""

echo "======================================"
echo -e "${GREEN}✓ All tests passed!${NC}"
echo "======================================"
echo ""
echo "Container is running and ready."
echo "Container ID: $CONTAINER_ID"
echo "Container Name: timetracking-dev-test"
echo ""
echo "To connect to the container:"
echo "  docker exec -it timetracking-dev-test zsh"
echo ""
echo "To stop and remove the container:"
echo "  docker rm -f timetracking-dev-test"
echo ""
echo "To use with Zed:"
echo "  The container is working! Try 'Reopen in Container' in Zed now."
echo ""
