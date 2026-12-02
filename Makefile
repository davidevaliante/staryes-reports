.PHONY: build run start stop logs clean

# Build the application
build:
	CGO_ENABLED=0 go build -o staryes-reports .

# Run the application in the foreground
run: build
	./staryes-reports

# Start the application in the background with logging
start:
	nohup ./staryes-reports > output.log 2>&1 &
	@echo "Application started in background. Check output.log for logs."

# Stop the running application
stop:
	@pkill -f "./staryes-reports" || echo "No running process found"

# View logs
logs:
	tail -f output.log

# Clean build artifacts
clean:
	rm -f staryes-reports output.log
