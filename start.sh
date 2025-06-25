#!/bin/bash

# Lions Forum - Start Script
echo "🦁 Starting Lions Forum..."

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed. Please install Go first."
    exit 1
fi

# Install dependencies
echo "📦 Installing dependencies..."
go mod tidy

# Check if build is successful
echo "🔨 Building application..."
if go build -o lions main.go; then
    echo "✅ Build successful!"
else
    echo "❌ Build failed!"
    exit 1
fi

# Start the server
echo "🚀 Starting server on http://localhost:8080"
echo "Press Ctrl+C to stop the server"
echo "---"

# Run the application
./lions 