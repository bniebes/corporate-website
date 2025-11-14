#!/bin/zsh

export AWS_DEFAULT_REGION=eu-central-1
export AWS_ACCESS_KEY_ID=
export AWS_SECRET_ACCESS_KEY=

local AWS_ACCOUNT_ID=
local URL=${AWS_ACCOUNT_ID}.dkr.ecr.${AWS_DEFAULT_REGION}.amazonaws.com
local IMAGE=corporate-website
local TAG=2025-1

aws configure list
aws ecr get-login-password --region ${AWS_DEFAULT_REGION} | docker login --username AWS --password-stdin ${URL}
docker buildx build \
		--platform linux/amd64,linux/arm64 \
		--file Containerfile \
		--tag ${URL}/${IMAGE}:${TAG} \
		--push \
		.
