FROM registry.cn-shanghai.aliyuncs.com/s7-cicd/gobuilder:v1.0.2 AS builder
COPY . /build
WORKDIR /build

RUN make build && mv /build/bin/* /build/bin/server

FROM registry.cn-shanghai.aliyuncs.com/s7-cicd/gorunner:v1.0.0
WORKDIR /app
COPY --from=builder /build/bin/server .

#EXPOSE 8000
EXPOSE 9000
VOLUME /data/conf

CMD ["./server", "-conf", "/data/conf"]
