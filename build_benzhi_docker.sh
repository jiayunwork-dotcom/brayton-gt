#!/bin/bash
# Exit immediately if any command fails.
set -e

# First argument is the image name; default to "my-project" if omitted.
IMAGE_NAME=${1:-my-project}
# Second argument is the target platform; default to "linux/amd64".
DOCKER_PLATFORM=${2:-linux/amd64}

# Build using the evaluation-specific benzhi.Dockerfile (bypasses the project's own Dockerfile).
docker build --platform $DOCKER_PLATFORM -f benzhi.Dockerfile -t $IMAGE_NAME .

# Print success and next-step guidance.
echo ""
echo "Docker image '$IMAGE_NAME' built successfully!"
echo ""
echo "Next steps (for testing):"
echo "  - Interactive shell: docker run -it $IMAGE_NAME:latest"
echo ""
