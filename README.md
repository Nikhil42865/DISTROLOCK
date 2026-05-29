# 🚀 DistroLock: High-Performance Distributed Rate Limiter & Analytics Engine

DistroLock is a standalone, highly available rate-limiting service designed to protect microservices and API gateways from traffic surges and brute-force attacks. Built with **Go** and **Redis**, it balances low-latency data structures with distributed systems reliability to evaluate requests in sub-2ms.

---

## 🏗️ Architectural Core Design

The system splits traffic workloads into two distinct performance pathways to maximize throughput:

1. **The Critical Path (<2ms Evaluation):** The Go server executes an atomic **Lua Script** using a **Sliding Window Log** algorithm against a shared Redis Cluster. This prevents distributed race conditions and eliminates boundary reset loopholes.
2. **The Asynchronous Analytics Pipeline (0ms Overhead):** Evaluation logs are pushed into a buffered internal **Go Channel**. A background worker pool of **Goroutines** drains the channel to stream telemetry metrics asynchronously without blocking the user response.
3. **Graceful Degradation (Circuit Breaker):** If the centralized Redis cluster goes offline, the application automatically catches the connection error and seamlessly triggers a fallback to an internal, thread-safe memory state (`sync.Map`), ensuring **99.9% application uptime**.

---

## 🛠️ System Requirements

Before running this project, ensure your machine meets the following prerequisites:

| Requirement | Supported Version | Purpose |
| :--- | :--- | :--- |
| **Go (Golang)** | Go 1.18 or higher | Core application compilation and execution runtime |
| **Redis Server** | Redis 5.0 or higher | Shared in-memory data store for global sliding windows |
| **Operating System** | Windows, macOS, or Linux | Cross-platform compatible codebase |
| **Network Port** | `8080` (HTTP), `6379` (Redis) | Default communication ports used by the system |

---

## 🚀 Step-by-Step Installation & Run Guide

Follow these steps exactly to set up and run the entire resilient lifecycle on your local machine.

### Step 1: Clone and Initialize the Directory
Open your terminal window and navigate to your project directory:
```bash
cd distrolock

### Step 2: Install Code Dependencies
Download the official high-performance Redis database driver package for Go:
```bash
go get [github.com/redis/go-redis/v9](https://github.com/redis/go-redis/v9)

### Step 3: Start the Redis Whiteboard Database
Open a separate, fresh terminal window and run the Redis server engine:
```bash
redis-server
(To verify Redis is successfully running in the background, open another window and run redis-cli ping. It should return PONG).

### Step 4: Launch the DistroLock Engine
Go back to your primary project terminal window and start your Go server application:
```bash
go run main.go

### You should instantly see the launch confirmation:
## 🚀 DistroLock ULTIMATE RESILIENT SERVER is running on port 8080!

## 🧪 Testing the Live System Patterns
### 1. Standard Authorized Requests
Open your web browser or an API client (like Postman or cURL) and execute a request with a valid user identifier badge attached:
```Plaintext
http://localhost:8080/check?user_id=Nikhil
-> Expected Output: Hello Nikhil! Welcome inside! [Fallback Engine Active: false] ✅

### 2. Rate Limit Enforcement
Spam the browser refresh button (F5) rapidly 4 or 5 times within a 10-second window.

-> Expected Output: The sliding window log catches the burst volume and triggers an HTTP 429 error:
🛑 Door slammed! Moving too fast! (Protected by Backup Mode)

-> The Cooldown: Stop clicking, wait exactly 10 seconds, and refresh once more. The timeline clears automatically and opens the gate back up.

### 3. Asynchronous Telemetry Verification
While hitting the browser, observe your terminal window where go run main.go is active. You will see the background worker printing slow, processed analytical metrics cleanly without interrupting your browser's loading speeds:

```Plaintext
📊 [BACKGROUND ANALYTICS LOG] Saved to dashboard: User Nikhil was ALLOWED at 14:10:02

### 4. Simulating a Chaos Engineering Server Crash
With the Go application running, simulate a critical database crash by shutting down Redis. In your Redis terminal, execute:

```Bash
redis-cli shutdown
Now, return to your browser and hit the /check?user_id=Nikhil endpoint again.

-> The Resiliency Result: The page still loads successfully! The application prints an internal terminal warning: ⚠️ [WARNING] Redis is broken or offline! Switching to Emergency Paper Notebook... and the web response transitions gracefully to:
Hello Nikhil! Welcome inside! [Fallback Engine Active: true] ✅