# syntax=docker/dockerfile:1

# STAGE 1: BUILD STATIC BINARIES
# RUN ON THE BUILD MACHINE AND CROSS COMPILE, SO AN ARM64 MAC CAN BUILD FOR AN AMD64 VPS WITHOUT EMULATION
FROM --platform=$BUILDPLATFORM golang:1.27.5 AS build
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src

# COPY MODULE FILES FIRST SO DEPENDENCIES STAY CACHED UNTIL go.mod OR go.sum CHANGES
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

# COPY THE SOURCE, .dockerignore KEEPS .env AND TESTS OUT
COPY . .

# BUILD STATIC BINARIES: NO CGO, NO DEBUG SYMBOLS, NO LOCAL PATHS
# cmd/dev IS THE HTTP SERVER, cmd/createadmin CREATES THE FIRST ADMIN ACCOUNT
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/dev && \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /out/createadmin ./cmd/createadmin

# STAGE 2: RUNTIME IMAGE WITH NOTHING BUT THE BINARIES
FROM scratch

# CA CERTIFICATES ARE NEEDED FOR HTTPS TO NEON AND R2, SCRATCH HAS NONE
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /out/api /api
COPY --from=build /out/createadmin /createadmin

# RUN AS A NON ROOT USER, A NUMERIC ID WORKS BECAUSE SCRATCH HAS NO /etc/passwd
USER 65532:65532

# THE SERVER READS PORT FROM THE ENVIRONMENT AND FALLS BACK TO 8080
EXPOSE 8080
ENTRYPOINT ["/api"]
