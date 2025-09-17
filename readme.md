# Leaky Bucket Algorithm in Go

## 📖 What is the Leaky Bucket Algorithm?

The **Leaky Bucket algorithm** is a **rate-limiting technique**.  
It controls the rate of processing incoming requests, allowing bursts but ensuring a **steady outflow**.

- Requests enter the "bucket."
- Requests are processed (leak out) at a fixed rate.
- If the bucket is full, extra requests are **rejected**.

---

## 🏗 How It Works

1. **Bucket Capacity** – Maximum number of requests waiting to be processed.
2. **Leak Rate** – Time interval between processing each request.
3. **Queue** – Stores pending requests in a FIFO manner.
4. **Processing** – Requests leak out steadily via a ticker.

**Example GIF Flow:**

