# Running Backend Locally with GitHub Actions Integration

This document outlines how to run all services locally on your laptop while allowing GitHub Actions (running in the cloud) to stream test results to your local backend using tunneling services.

## Overview

**Problem:** GitHub Actions runners run in the cloud and cannot directly access services running on your local laptop.

**Solution:** Use a tunneling service to create a secure proxy from the cloud to your local backend.

## Architecture

```
GitHub Actions Runner (Cloud)
    ↓ HTTPS
Tunneling Service (Cloud Proxy)
    ↓ HTTPS Tunnel
Your Laptop (localhost:8081)
    ↓
Docker Backend (localhost:8081 → container:8080)
    ↓
SQLite Database (shared with Grafana via Docker volume)
```

## Tunneling Service Options

### Option 1: ngrok (Recommended for POC)

**Pros:**
- ✅ Easy setup (single command)
- ✅ Free tier available
- ✅ Stable and reliable
- ✅ HTTPS by default
- ✅ Web UI for monitoring

**Cons:**
- ⚠️ Free tier: URL changes on restart (can use static domain with paid plan)
- ⚠️ Free tier: Limited bandwidth

**Setup:**

1. **Install ngrok:**
   ```bash
   # macOS
   brew install ngrok
   
   # Or download from https://ngrok.com/download
   ```

2. **Sign up for free account:**
   - Go to https://ngrok.com/signup
   - Get your authtoken from dashboard

3. **Authenticate:**
   ```bash
   ngrok config add-authtoken YOUR_AUTH_TOKEN
   ```

4. **Start tunnel:**
   ```bash
   # Expose local backend (port 8081)
   ngrok http 8081
   ```

5. **Get public URL:**
   ```
   Forwarding: https://abc123.ngrok-free.app -> http://localhost:8081
   ```

6. **Set GitHub Secret:**
   - Go to your GitHub repo → Settings → Secrets and variables → Actions
   - Add secret: `BACKEND_URL` = `https://abc123.ngrok-free.app`

**Note:** With free tier, the URL changes each time you restart ngrok. For stable URLs, consider:
- Using ngrok's paid plan for static domains
- Or using Cloudflare Tunnel (free, static URLs)

---

### Option 2: Cloudflare Tunnel (Cloudflared) - Recommended for Production

**Pros:**
- ✅ Free forever
- ✅ Static URLs (no random subdomain)
- ✅ No bandwidth limits
- ✅ Built-in security (Cloudflare network)
- ✅ Can run as service

**Cons:**
- ⚠️ Requires Cloudflare account
- ⚠️ Slightly more complex setup

**Setup:**

1. **Install cloudflared:**
   ```bash
   # macOS
   brew install cloudflare/cloudflare/cloudflared
   ```

2. **Login:**
   ```bash
   cloudflared tunnel login
   ```

3. **Create tunnel:**
   ```bash
   cloudflared tunnel create test-management-backend
   ```

4. **Create config file** (`~/.cloudflared/config.yml`):
   ```yaml
   tunnel: test-management-backend
   credentials-file: ~/.cloudflared/TUNNEL_ID.json
   
   ingress:
     - hostname: test-management-backend.YOUR_DOMAIN.com
       service: http://localhost:8081
     - service: http_status:404
   ```

5. **Run tunnel:**
   ```bash
   cloudflared tunnel run test-management-backend
   ```

6. **Set GitHub Secret:**
   - `BACKEND_URL` = `https://test-management-backend.YOUR_DOMAIN.com`

---

### Option 3: localtunnel (Simple Alternative)

**Pros:**
- ✅ No account required
- ✅ Very simple: `npx localtunnel --port 8081`

**Cons:**
- ⚠️ URLs change on restart
- ⚠️ Less reliable than ngrok/Cloudflare
- ⚠️ No authentication by default

**Setup:**

```bash
# Install and run
npx localtunnel --port 8081

# Output: https://random-subdomain.loca.lt
# Set GitHub Secret: BACKEND_URL = https://random-subdomain.loca.lt
```

---

## Complete Setup Guide (Using ngrok)

### Step 1: Start Local Services

```bash
# Start backend and Grafana
docker compose up -d backend grafana

# Verify backend is running
curl http://localhost:8081/health
# Should return: OK
```

### Step 2: Start ngrok Tunnel

```bash
# In a separate terminal
ngrok http 8081

# Note the forwarding URL (e.g., https://abc123.ngrok-free.app)
```

### Step 3: Configure GitHub Actions

1. **Add GitHub Secret:**
   - Repository → Settings → Secrets and variables → Actions
   - New repository secret:
     - Name: `BACKEND_URL`
     - Value: `https://abc123.ngrok-free.app` (your ngrok URL)

2. **Update Workflow Files:**
   ```yaml
   - name: Stream test results
     env:
       BACKEND_URL: ${{ secrets.BACKEND_URL }}
     run: |
       ./streamer/streamer \
         --file test-results.json \
         --backend-url $BACKEND_URL \
         --tool go \
         --test-type unit
   ```

### Step 4: Test the Connection

```bash
# From your laptop, test the tunneled URL
curl https://abc123.ngrok-free.app/health
# Should return: OK
```

---

## Database Sharing (SQLite)

**Good News:** SQLite database sharing works perfectly with Docker volumes, even with tunneling!

### How It Works:

1. **Backend writes to SQLite:**
   - Database stored in Docker volume: `backend-data`
   - Path: `/app/data/test_results.db` (inside container)
   - Mapped to: Docker volume `backend-data`

2. **Grafana reads from SQLite:**
   - Same Docker volume mounted read-only: `backend-data:/var/lib/grafana/db:ro`
   - Path: `/var/lib/grafana/db/test_results.db` (inside Grafana container)
   - Same physical database file!

3. **No conflicts:**
   - SQLite handles concurrent reads fine
   - Grafana mounts read-only, so no write conflicts
   - Backend is the only writer

### Current Setup (Already Works):

```yaml
# docker-compose.yml
services:
  backend:
    volumes:
      - backend-data:/app/data  # Backend writes here
  
  grafana:
    volumes:
      - backend-data:/var/lib/grafana/db:ro  # Grafana reads here
```

**This setup works perfectly!** No changes needed.

---

## Security Considerations

### For POC (ngrok free tier):

1. **URL is public** - Anyone with the URL can access your backend
2. **No authentication** - Backend accepts requests from anyone
3. **Mitigation:**
   - Use ngrok's IP whitelist (paid feature)
   - Or add basic auth to backend (see below)
   - Or use Cloudflare Tunnel with access policies

### Adding Basic Authentication (Optional):

**Backend changes needed:**

```go
// backend/handlers.go
func (s *Server) handleTestResults(w http.ResponseWriter, r *http.Request) {
    // Basic auth check
    username, password, ok := r.BasicAuth()
    if !ok || username != os.Getenv("API_USER") || password != os.Getenv("API_PASSWORD") {
        w.Header().Set("WWW-Authenticate", `Basic realm="Test Management API"`)
        http.Error(w, "Unauthorized", http.StatusUnauthorized)
        return
    }
    // ... rest of handler
}
```

**GitHub Actions:**
```yaml
env:
  BACKEND_URL: ${{ secrets.BACKEND_URL }}
  # URL format: https://username:password@abc123.ngrok-free.app
```

---

## Keeping Tunnel Running

### Option 1: Manual (POC)

Just keep ngrok running in a terminal:
```bash
ngrok http 8081
```

### Option 2: Background Service (Production)

**macOS (using launchd):**

Create `~/Library/LaunchAgents/com.testmanagement.ngrok.plist`:
```xml
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>com.testmanagement.ngrok</string>
    <key>ProgramArguments</key>
    <array>
        <string>/opt/homebrew/bin/ngrok</string>
        <string>http</string>
        <string>8081</string>
    </array>
    <key>RunAtLoad</key>
    <true/>
    <key>KeepAlive</key>
    <true/>
</dict>
</plist>
```

Load it:
```bash
launchctl load ~/Library/LaunchAgents/com.testmanagement.ngrok.plist
```

---

## Troubleshooting

### Issue: ngrok URL changes on restart

**Solution:** Use Cloudflare Tunnel for static URLs, or update GitHub secret when URL changes.

### Issue: GitHub Actions can't reach backend

**Checklist:**
1. ✅ Is ngrok running? (`curl https://YOUR_URL.ngrok-free.app/health`)
2. ✅ Is backend running? (`curl http://localhost:8081/health`)
3. ✅ Is GitHub secret set correctly?
4. ✅ Check ngrok web UI: http://localhost:4040 (shows all requests)

### Issue: Database not updating

**Check:**
- Backend is writing to correct volume
- Grafana is reading from same volume
- Check Docker volumes: `docker volume inspect test-management-poc_backend-data`

---

## Recommended Approach for POC

**For quick POC:**
1. Use **ngrok** (easiest setup)
2. Keep it running manually
3. Update GitHub secret if URL changes
4. No authentication needed for POC

**For production:**
1. Use **Cloudflare Tunnel** (static URLs, free)
2. Set up as background service
3. Add basic authentication to backend
4. Use Cloudflare Access policies

---

## Next Steps

1. Choose tunneling service (ngrok recommended for POC)
2. Set up tunnel and get public URL
3. Add `BACKEND_URL` to GitHub Secrets
4. Create GitHub Actions workflows (see Milestone 3)
5. Test end-to-end: Push code → GitHub Actions runs → Results stream to local backend → View in Grafana

---

## References

- ngrok: https://ngrok.com/docs
- Cloudflare Tunnel: https://developers.cloudflare.com/cloudflare-one/connections/connect-apps/
- localtunnel: https://github.com/localtunnel/localtunnel

