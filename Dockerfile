FROM golang
WORKDIR /app
COPY . /app
RUN go build -o bin/timer_bot ./cmd/bot
CMD ["bin/timer_bot"]