FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

FROM gcr.io/distroless/static:nonroot
WORKDIR /app
COPY --from=build /out/api /app/api
COPY config/skills.yaml /app/config/skills.yaml
ENV SKILLS_FILE=/app/config/skills.yaml PORT=8080
EXPOSE 8080
ENTRYPOINT ["/app/api"]
