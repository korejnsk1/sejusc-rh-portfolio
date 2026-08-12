# syntax=docker/dockerfile:1

# ---- build stage -----------------------------------------------------------
FROM golang:1.23-alpine AS build

RUN apk add --no-cache git ca-certificates

WORKDIR /src

COPY go.mod ./
# go.sum não é versionado neste scaffold inicial (não há Go instalado na
# máquina que o gerou); `go mod tidy` resolve e fixa as versões aqui dentro
# do build, com cache de módulos entre builds via --mount=type=cache.
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download 2>/dev/null || true

COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go mod tidy && \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

# ---- runtime stage ----------------------------------------------------------
FROM alpine:3.20 AS runtime

RUN apk add --no-cache ca-certificates tzdata && \
    addgroup -S app && adduser -S app -G app

WORKDIR /app
COPY --from=build /out/api ./api

# Pré-cria o diretório do volume de arquivos gerados (folhas de
# frequência) com o dono certo — o container roda como usuário não-root
# (`app`), e um volume nomeado montado num caminho ainda inexistente na
# imagem herda a dona do path *dentro da imagem* na primeira montagem. Sem
# isso, o volume nasce dono de root e o processo não-root não consegue
# escrever nele (ver internal/frequencia/storage.go).
RUN mkdir -p /data/arquivos && chown -R app:app /data/arquivos

USER app
EXPOSE 8001

HEALTHCHECK --interval=15s --timeout=3s --start-period=15s --retries=5 \
    CMD wget -q -O- http://127.0.0.1:8001/api/health || exit 1

ENTRYPOINT ["./api"]
