FROM gcr.io/distroless/static:nonroot
ARG TARGETARCH
WORKDIR /
COPY --chmod=755 bin/audit-instance_linux_${TARGETARCH} /audit-instance
ENTRYPOINT ["/audit-instance"]
CMD ["help"]
