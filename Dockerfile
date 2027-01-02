FROM golang:alpine AS build
WORKDIR /app

COPY ./go.mod .

RUN go mod download

COPY . .

RUN go build -o /out/job-q ./queue

FROM alpine
COPY --from=build /out/job-q /out/job-q
ENTRYPOINT ["/out/job-q"]
