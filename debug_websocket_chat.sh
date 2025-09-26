#!/bin/bash

# Debug WebSocket Chat Issues
echo "🔍 Debugging WebSocket Chat Issues"
echo "=================================="

BASE_URL="http://localhost:8080/api/v1"
WS_URL="ws://localhost:8080/api/v1"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
PURPLE='\033[0;35m'
NC='\033[0m' # No Color

echo ""
echo -e "${BLUE}🔍 Диагностика проблемы: чаты появляются и исчезают${NC}"
echo "=================================================="

# Check server availability
echo "1️⃣ Проверка доступности сервера..."
if curl -s "$BASE_URL/../health" > /dev/null 2>&1; then
    echo -e "${GREEN}✅ Сервер доступен${NC}"
else
    echo -e "${RED}❌ Сервер недоступен${NC}"
    echo "Запустите сервер: go run cmd/server/main.go"
    exit 1
fi

echo ""
echo "2️⃣ Проверка WebSocket статистики..."
if [ "$CUSTOMER_TOKEN" != "" ]; then
    WS_STATS=$(curl -s -H "Authorization: Bearer $CUSTOMER_TOKEN" \
        "$BASE_URL/ws/stats?request_id=11" 2>/dev/null)
    echo "WebSocket статистика: $WS_STATS"
else
    echo -e "${YELLOW}⚠️  Установите CUSTOMER_TOKEN для проверки статистики${NC}"
fi

echo ""
echo "3️⃣ Проверка сообщений через REST API..."
if [ "$CUSTOMER_TOKEN" != "" ]; then
    MESSAGES=$(curl -s -H "Authorization: Bearer $CUSTOMER_TOKEN" \
        "$BASE_URL/requests/11/messages?limit=5" 2>/dev/null)
    echo "Последние сообщения: $MESSAGES"
else
    echo -e "${YELLOW}⚠️  Установите CUSTOMER_TOKEN для проверки сообщений${NC}"
fi

echo ""
echo -e "${PURPLE}🐛 Возможные причины проблемы:${NC}"
echo "=============================="

echo ""
echo "1️⃣ WebSocket соединение закрывается слишком быстро:"
echo "   • Проверьте таймауты в коде (60 секунд read deadline)"
echo "   • Убедитесь, что клиент отправляет pong на ping сообщения"
echo "   • Проверьте, не блокируется ли канал Send"

echo ""
echo "2️⃣ Проблемы с каналом Send:"
echo "   • Канал может быть заполнен (размер 256)"
echo "   • При заполнении канала соединение закрывается"
echo "   • Проверьте логи на 'send channel full'"

echo ""
echo "3️⃣ Проблемы с регистрацией/дерегистрацией клиентов:"
echo "   • Клиент регистрируется и сразу дерегистрируется"
echo "   • Проверьте логи на 'Client registered' и 'Client unregistered'"

echo ""
echo "4️⃣ Проблемы на фронтенде:"
echo "   • WebSocket соединение не обрабатывает ошибки правильно"
echo "   • Сообщения добавляются в DOM и сразу удаляются"
echo "   • Проблемы с состоянием React/Vue компонентов"

echo ""
echo -e "${PURPLE}🔧 Диагностические команды:${NC}"
echo "=========================="

echo ""
echo "📋 Проверка логов сервера:"
echo "tail -f server.log | grep -E '(WebSocket|Client|registered|unregistered|send channel)'"

echo ""
echo "📋 Тест WebSocket соединения с wscat:"
echo "npm install -g wscat"
echo "wscat -c 'ws://localhost:8080/api/v1/ws/chat/11' -H 'Authorization: Bearer \$TOKEN'"

echo ""
echo "📋 Тест с curl для проверки HTTP upgrade:"
echo "curl -i -N -H 'Connection: Upgrade' -H 'Upgrade: websocket' \\"
echo "     -H 'Sec-WebSocket-Version: 13' -H 'Sec-WebSocket-Key: test' \\"
echo "     -H 'Authorization: Bearer \$TOKEN' \\"
echo "     'http://localhost:8080/api/v1/ws/chat/11'"

echo ""
echo -e "${PURPLE}🛠️ Возможные исправления:${NC}"
echo "========================"

echo ""
echo "1️⃣ Увеличить размер канала Send:"
echo "   Send: make(chan ws.WebSocketMessage, 1024) // вместо 256"

echo ""
echo "2️⃣ Добавить более подробное логирование:"
echo "   • Логировать каждое подключение/отключение"
echo "   • Логировать отправку каждого сообщения"
echo "   • Логировать ошибки WebSocket"

echo ""
echo "3️⃣ Улучшить обработку ошибок:"
echo "   • Не закрывать соединение при заполненном канале"
echo "   • Добавить retry логику"
echo "   • Улучшить graceful shutdown"

echo ""
echo "4️⃣ Проверить фронтенд код:"
echo "   • Убедиться, что WebSocket не переподключается постоянно"
echo "   • Проверить обработку onmessage событий"
echo "   • Убедиться, что сообщения не удаляются из DOM"

echo ""
echo -e "${PURPLE}🧪 Тестовый JavaScript код для браузера:${NC}"
echo "========================================"

cat << 'EOF'
// Откройте консоль браузера и выполните этот код
const token = 'your_jwt_token_here';
const ws = new WebSocket('ws://localhost:8080/api/v1/ws/chat/11', [], {
  headers: { 'Authorization': 'Bearer ' + token }
});

ws.onopen = function(event) {
  console.log('✅ WebSocket подключен:', event);
};

ws.onmessage = function(event) {
  console.log('📨 Получено сообщение:', JSON.parse(event.data));
};

ws.onclose = function(event) {
  console.log('❌ WebSocket закрыт:', event.code, event.reason);
};

ws.onerror = function(error) {
  console.log('🚨 WebSocket ошибка:', error);
};

// Отправить тестовое сообщение
setTimeout(() => {
  if (ws.readyState === WebSocket.OPEN) {
    ws.send(JSON.stringify({
      type: 'chat',
      data: {
        content: 'Тестовое сообщение из консоли',
        receiver_id: null
      }
    }));
    console.log('📤 Сообщение отправлено');
  } else {
    console.log('❌ WebSocket не готов, состояние:', ws.readyState);
  }
}, 1000);
EOF

echo ""
echo -e "${PURPLE}📊 Мониторинг WebSocket соединений:${NC}"
echo "=================================="

if [ "$CUSTOMER_TOKEN" != "" ]; then
    echo ""
    echo "🔄 Проверка статистики каждые 2 секунды (Ctrl+C для остановки):"
    
    while true; do
        STATS=$(curl -s -H "Authorization: Bearer $CUSTOMER_TOKEN" \
            "$BASE_URL/ws/stats?request_id=11" 2>/dev/null)
        TIMESTAMP=$(date '+%H:%M:%S')
        echo "[$TIMESTAMP] $STATS"
        sleep 2
    done
else
    echo -e "${YELLOW}⚠️  Установите CUSTOMER_TOKEN для мониторинга:${NC}"
    echo "export CUSTOMER_TOKEN='your_customer_token'"
    echo "export ENGINEER_TOKEN='your_engineer_token'"
fi

echo ""
echo -e "${GREEN}🎯 Следующие шаги для диагностики:${NC}"
echo "================================="
echo "1. Откройте test_websocket_client.html в браузере"
echo "2. Вставьте ваш JWT token и подключитесь к WebSocket"
echo "3. Проверьте логи сервера на ошибки WebSocket"
echo "4. Используйте wscat для тестирования WebSocket соединения"
echo "5. Проверьте код фронтенда на правильную обработку сообщений"
echo "6. Убедитесь, что токены валидны и не истекли"

echo ""
echo -e "${PURPLE}🌐 Тестовый HTML клиент:${NC}"
echo "======================="
echo "Откройте файл test_websocket_client.html в браузере:"
echo "file://$(pwd)/test_websocket_client.html"
echo ""
echo "Или запустите простой HTTP сервер:"
echo "python3 -m http.server 8000"
echo "Затем откройте: http://localhost:8000/test_websocket_client.html"

echo ""
echo -e "${PURPLE}🔧 Исправления в коде:${NC}"
echo "====================="
echo "✅ Увеличен размер канала Send с 256 до 1024"
echo "✅ Убрано автоматическое закрытие соединения при заполненном канале"
echo "✅ Добавлено подробное логирование WebSocket событий"
echo "✅ Улучшена обработка ошибок broadcast сообщений"
