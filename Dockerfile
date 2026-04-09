FROM ubuntu:latest
RUN apt-get update && apt-get install -y \
    sqlite3 \
    libsqlite3-dev \
    && rm -rf /var/lib/apt/lists/*
WORKDIR /opt/scheduler
COPY go-basic-final ./
COPY web /opt/scheduler/web
RUN mkdir /opt/scheduler/data
EXPOSE 7540
ENV TODO_DBFILE=/opt/scheduler/data/scheduler.db
CMD ["/opt/scheduler/go-basic-final"]

