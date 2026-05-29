package main

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

type LogEvent struct {
	UserID    string
	Timestamp string
	Status    string
}

var mailbox = make(chan LogEvent, 100)
var ctx = context.Background()
var rdb *redis.Client

// 1. THE EMERGENCY PAPER NOTEBOOK (Local Backup Memory)
// sync.Map is a special map that can be safely shared by multiple workers at once.
var backupNotebook sync.Map

const slidingWindowLua = `
local key = KEYS[1]
local now = tonumber(ARGV[1])
local window = tonumber(ARGV[2])
local limit = tonumber(ARGV[3])
local clearBefore = now - window
redis.call('ZREMRANGEBYSCORE', key, 0, clearBefore)
local currentRequests = redis.call('ZCARD', key)
if currentRequests < limit then
    redis.call('ZADD', key, now, now)
    redis.call('PEXPIRE', key, window)
    return 1
else
    return 0
end`

func main() {
	// We intentionally set a short timeout so if Redis is dead, we don't wait forever!
	rdb = redis.NewClient(&redis.Options{
		Addr:        "localhost:6379",
		DialTimeout: 2 * time.Second, // Give up trying to connect after 2 seconds
	})

	go backgroundAssistant()

	http.HandleFunc("/check", gatekeeperHandler)

	fmt.Println("🚀 DistroLock ULTIMATE RESILIENT SERVER is running on port 8080!")
	http.ListenAndServe(":8080", nil)
}

func gatekeeperHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("❌ Missing user_id"))
		return
	}

	redisKey := "sliding_limit:" + userID
	nowMs := time.Now().UnixNano() / int64(time.Millisecond)
	windowMs := 10000
	maxLimit := 3

	var isAllowed bool

	// 2. TRY ASKING REDIS FIRST
	result, err := rdb.Eval(ctx, slidingWindowLua, []string{redisKey}, nowMs, windowMs, maxLimit).Result()

	if err != nil {
		// 💥 REDIS IS DOWN! TRIGGER EMERGENCY FALLBACK!
		fmt.Println("⚠️ [WARNING] Redis is broken or offline! Switching to Emergency Paper Notebook...")

		// 3. Look up how many times they visited in our backup paper notebook
		// sync.Map uses .Load() to read data
		val, found := backupNotebook.Load(userID)
		
		var currentVisits int
		if found {
			currentVisits = val.(int) // Convert the raw data into a real number
		} else {
			currentVisits = 0
		}

		if currentVisits < maxLimit {
			isAllowed = true
			// Save the updated score back into the emergency notebook (.Store)
			backupNotebook.Store(userID, currentVisits+1)
			
			// Start a little background timer to clear this user's data after 10 seconds
			go func(user string) {
				time.Sleep(10 * time.Second)
				backupNotebook.Delete(user)
				fmt.Printf("🧹 [CLEANUP] Emergency notebook cleared data for %s\n", user)
			}(userID)
			
		} else {
			isAllowed = false
		}

	} else {
		// Redis worked perfectly! Read the answer from the script
		isAllowed = result.(int64) == 1
	}

	// 4. Send telemetry log data to our mailbox
	statusText := "ALLOWED"
	if !isAllowed {
		statusText = "BLOCKED"
	}
	mailbox <- LogEvent{
		UserID:    userID,
		Timestamp: time.Now().Format("15:04:05"),
		Status:    statusText,
	}

	// 5. Respond back to the user's web browser
	if !isAllowed {
		w.WriteHeader(http.StatusTooManyRequests)
		w.Write([]byte("🛑 Door slammed! Moving too fast! (Protected by Backup Mode)"))
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(fmt.Sprintf("Hello %s! Welcome inside! [Fallback Engine Active: %t] ✅", userID, err != nil)))
}

func backgroundAssistant() {
	for note := range mailbox {
		fmt.Printf("📊 [BACKGROUND ANALYTICS LOG] Saved to dashboard: User %s was %s at %s\n", 
			note.UserID, note.Status, note.Timestamp)
	}
}