#!/bin/bash
# Quick Test Guide for LLM Gateway

echo "=== LLM Gateway Test Guide ==="
echo ""

# 1. Build test
echo "1. Testing build..."
go build -o gateway
if [ $? -eq 0 ]; then
    echo "✅ Build successful"
else
    echo "❌ Build failed"
    exit 1
fi

# 2. Unit tests
echo ""
echo "2. Running unit tests..."
go test -v
echo ""

# 3. Health check test (requires running server)
echo "3. To test the running server:"
echo "   Terminal 1: ./gateway"
echo "   Terminal 2: curl http://localhost:8080/health"
echo ""
echo "4. Test chat completion:"
echo "   curl -X POST http://localhost:8080/v1/chat/completions \\"
echo "     -H 'Content-Type: application/json' \\"
echo "     -d '{\"model\": \"gpt-4\", \"messages\": [{\"role\": \"user\", \"content\": \"Hi\"}]}'"
echo ""
echo "5. Test metrics:"
echo "   curl http://localhost:8080/metrics"
echo ""

echo "Note: You need valid API keys in config.yaml for actual provider calls"
