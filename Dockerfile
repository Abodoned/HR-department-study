FROM golang:1.27.5-bookworm

WORKDIR /app

COPY . .

RUN go mod tidy 

CMD ["make","service-run"]