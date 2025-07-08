
lsof -ti:8080 | xargs kill -9 2>/dev/null || true