#-----------------------------------------------------------------------------
# base

ARG DOCKER_REGISTRY="harbor.kube01.*******"

FROM ${DOCKER_REGISTRY}/auto/uz/softcore:base AS base
ARG GIT_SHA=""
LABEL GIT_SHA=${GIT_COMMIT}
ENV TZ=Europe/Moscow
WORKDIR /app

#-----------------------------------------------------------------------------
# depends

FROM base as depends
ARG CI_GIT_URL=gitlab-vv.*******
ARG CI_GIT_USER=jenkins
ARG CI_GIT_TOKEN
ARG CI_CACHE_PROXY=https://nexus.int.*******/repository/go-proxy/
RUN echo "machine ${CI_GIT_URL} login ${CI_GIT_USER} password ${CI_GIT_TOKEN}" > ~/.netrc && chmod 600 ~/.netrc
COPY go.mod go.sum tools.go .
RUN go env -w GO111MODULE=on \ 
    && go env -w GOPRIVATE=${CI_GIT_URL} \
    && { test -n "${CI_CACHE_PROXY}" && go env -w GOPROXY=${CI_CACHE_PROXY} || true; } \
    && go mod download \
    && echo 'installing tools from tools.go...' \
    && cat tools.go | grep _ | awk -F'"' '{print $2}' | xargs -tI % go install %

#-----------------------------------------------------------------------------
# lint

FROM depends as lint
COPY . ./
RUN golangci-lint run -v --timeout 5m

#-----------------------------------------------------------------------------
# test

FROM depends as test
COPY . ./
ARG DOCKER_HOST
ARG DOCKER_AUTH_CONFIG
RUN mkdir -p /root/.docker && echo "${DOCKER_AUTH_CONFIG}" > /root/.docker/config.json
RUN gotestsum --junitfile report-test.xml --format testname -- -coverprofile=cover.out $(go list ./...) || true
RUN gocover-cobertura < cover.out > report-test-coverage.xml

#-----------------------------------------------------------------------------
# build

FROM depends as build
COPY . ./
RUN mkdir bin
RUN make build

#-----------------------------------------------------------------------------
# app

FROM base as app
RUN useradd appuser
COPY --from=build /app/bin .
USER appuser
ENTRYPOINT ["/app/api"]
