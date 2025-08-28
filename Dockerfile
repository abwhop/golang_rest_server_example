FROM nlmk-baseimages.dp.nlmk.com/alpine/3:latest
RUN apk --no-cache add ca-certificates
WORKDIR /app
ENV HTTP_PORT=8080
ENV GIN_MODE=release
# Copy the Pre-built binary file from the previous stage
COPY main .
USER user
# Expose port 8080 to the outside world
EXPOSE 8080
# Command to run the executable
CMD ["./main"]