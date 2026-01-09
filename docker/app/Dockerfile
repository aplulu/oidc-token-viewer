FROM golang:1.25-alpine AS backend-builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o server cmd/serve/main.go


FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /app

COPY --from=backend-builder --chown=nonroot:nonroot /app/server .

USER nonroot:nonroot

EXPOSE 8080

CMD ["./server"]
