FROM golang:1.26-alpine
RUN apk add --no-cache sqlite
WORKDIR /opt/scheduler
COPY go.mod go.sum /opt/scheduler
RUN go mod download
COPY . /opt/scheduler
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /opt/scheduler/go-basic-final 
EXPOSE 7540
ENV TODO_DBFILE=/opt/scheduler/data/scheduler.db
CMD ["/opt/scheduler/go-basic-final"]
