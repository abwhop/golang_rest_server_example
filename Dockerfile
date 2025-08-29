FROM nlmk-baseimages.dp.nlmk.com/alpine/3:latest
RUN apk --no-cache add ca-certificates
WORKDIR /app
ENV HTTP_PORT=8080
ENV GIN_MODE=release
COPY main .
USER user
EXPOSE 8080
CMD ["./main"]