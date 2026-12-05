# headscale.Dockerfile — imagem do FORK Witroch4/headscale (control plane Tailscale self-hosted)
#
# DESTINO: este arquivo vai pro fork Witroch4/headscale em docker/headscale.Dockerfile.
# O build context é o checkout do fork (HEADSCALE_SRC), NÃO o monorepo — replica a saída
# da imagem oficial (que sai via KO, sem Dockerfile no upstream).
#
# build.sh -> build_headscale() faz:  docker build -f "$HEADSCALE_SRC/docker/headscale.Dockerfile" "$HEADSCALE_SRC"
# Imagem:   ${REGISTRY:-witrocha}/witdev-headscale:${HEADSCALE_TAG:-0.28.0}   (single-arch amd64; manager1 é AMD)
#
# go.mod do v0.28.0 exige go 1.25.5 -> builder golang:1.25-bookworm.
# (Se um dia rebasear sobre main/v0.29-beta, bumpar o builder para go 1.26.x, senão o build falha.)

FROM golang:1.25-bookworm AS build
WORKDIR /src
COPY . .
ARG HS_VERSION=v0.28.0
RUN CGO_ENABLED=0 go build -trimpath \
      -ldflags="-s -w -X github.com/juanfont/headscale/hscontrol/types.Version=${HS_VERSION}" \
      -o /headscale ./cmd/headscale

# Mesma base distroless da imagem oficial (KO usa gcr.io/distroless/base-debian13).
FROM gcr.io/distroless/base-debian13:nonroot
COPY --from=build /headscale /headscale
# LICENSE (BSD-3) permanece no fork Witroch4/headscale — o .dockerignore do upstream o exclui do contexto de build.
EXPOSE 443 9090 50443 3478/udp
ENTRYPOINT ["/headscale"]
CMD ["serve"]

# [VALIDAR] o símbolo exato da var de versão (hscontrol/types.Version vs cmd/headscale/cli);
# sem o -X o `headscale version` reporta "dev". Conferir no fork antes do build final.
