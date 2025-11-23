FROM golang:latest
LABEL authors="error"

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o scheduler ./cmd/scheduler/

EXPOSE 8090
CMD ["./scheduler"]