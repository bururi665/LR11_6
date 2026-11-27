FROM rust:1-slim AS builder
WORKDIR /app
COPY Cargo.toml ./
# прогрев кэша зависимостей
RUN mkdir src && echo "fn main() {}" > src/main.rs && cargo build --release && rm -rf src
COPY src ./src
RUN touch src/main.rs && cargo build --release

FROM debian:bookworm-slim
COPY --from=builder /app/target/release/rust-service /usr/local/bin/rust-service
EXPOSE 8093
HEALTHCHECK --interval=10s --timeout=3s --start-period=2s --retries=3 \
  CMD ["rust-service", "healthcheck"]
CMD ["rust-service"]
