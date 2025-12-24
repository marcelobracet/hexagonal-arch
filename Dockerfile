FROM golang:1.25.4-alpine

WORKDIR /go/src 
ENV PATH="/go/bin:$PATH"

RUN go install github.com/golang/mock/mockgen@latest

CMD ["tail", "-f", "/dev/null"]