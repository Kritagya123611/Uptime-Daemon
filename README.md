# Uptime-Daemon



##  Description

Uptime-Daemon is a robust, containerized website monitoring solution built with Go. This project showcases a fully integrated system for real-time uptime tracking and automated alerting, all orchestrated using Docker and NGINX. Experience the power of networked microservices as Uptime-Daemon seamlessly coordinates multiple containers to deliver reliable monitoring and proactive email notifications when downtime is detected. Dive into this project to explore resilient container orchestration principles and gain practical insights into building scalable and reliable monitoring systems.

##  Tech Stack

-  Go


##  Run Commands

- **Run**: `go run .`
- **Build**: `go build`


##  Project Structure

```
.
├── go.mod
├── mailer
│   ├── Dockerfile
│   └── mailer.go
└── watcher
    ├── Dockerfile
    └── watcher.go
```

##  Development Setup

### Go Setup
1. Install Go (v1.18+ recommended)
2. Install dependencies: `go mod download`
3. Run the project: `go run .`


##  Contributing

Contributions are welcome! Here's how you can help:

1. **Fork** the repository
2. **Clone** your fork: `git clone https://github.com/Kritagya123611/Uptime-Daemon.git`
3. **Create** a new branch: `git checkout -b feature/your-feature`
4. **Commit** your changes: `git commit -am 'Add some feature'`
5. **Push** to your branch: `git push origin feature/your-feature`
6. **Open** a pull request

Please ensure your code follows the project's style guidelines and includes tests where applicable.

---
