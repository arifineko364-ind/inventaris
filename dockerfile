# ---------- Stage 1: Build ----------
FROM golang:1.21-bookworm AS builder

# Install GCC, GnuCOBOL, SQLite dev
RUN apt-get update && apt-get install -y \
    gcc \
    gnucobol \
    libsqlite3-dev \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .

# Kompilasi C dan COBOL
RUN gcc -O2 -Wall -o c/proses_stok c/proses_stok.c
RUN cobc -x -free -o cobol/lapstok cobol/lapstok.cob

# Build Go (CGO wajib untuk go-sqlite3)
RUN CGO_ENABLED=1 go build -o app .

# ---------- Stage 2: Runtime ----------
FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y \
    libc6 \
    libcob4 \
    sqlite3 \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app
COPY --from=builder /app/app .
COPY --from=builder /app/c/proses_stok c/
COPY --from=builder /app/cobol/lapstok cobol/
COPY --from=builder /app/templates templates/
COPY --from=builder /app/static static/
RUN mkdir -p data output

EXPOSE 8080
CMD ["./app"]