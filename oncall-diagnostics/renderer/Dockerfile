FROM grafana/grafana-image-renderer:v5.12.15
LABEL org.opencontainers.image.title="Grafana panel renderer for OnCall" \
      org.opencontainers.image.version="5.12.15-1"
ENV SERVER_ADDR=:8081 \
    BROWSER_GPU=false \
    GOMEMLIMIT=256MiB \
    GOMAXPROCS=1
USER 65532
