#!/bin/bash

# 🔄 Тестирование полного workflow: от accept offer до repair history с feedback + WebSocket
echo "🔄 Полный Workflow: Accept Offer → Repair History с Feedback + WebSocket Chat"
echo "=============================================================================="

# Цвета для вывода
GREEN='\033[0;32m'
RED='\033[0;31m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
PURPLE='\033[0;35m'
NC='\033[0m' # No Color

BASE_URL="http://localhost:8080/api/v1"

# Проверка доступности сервера
echo -e "${BLUE}🔍 Проверка доступности сервера...${NC}"
if curl -s "$BASE_URL/../health" > /dev/null 2>&1; then
    echo -e "${GREEN}✅ Сервер доступен${NC}"
else
    echo -e "${RED}❌ Сервер недоступен. Запустите сервер:${NC}"
    echo "   SERVER_HOST=0.0.0.0 go run cmd/server/main.go"
    exit 1
fi

echo ""
echo -e "${BLUE}📋 Workflow Steps:${NC}"
echo "1️⃣ Customer принимает предложение (Offer → ACCEPTED)"
echo "2️⃣ Engineer общается с клиентом"
echo "3️⃣ Engineer завершает заявку (Request → COMPLETED)"
echo "4️⃣ Customer подтверждает услугу"
echo "5️⃣ Engineer создает Repair History с feedback"
echo "6️⃣ Engineer завершает Repair History"

echo ""
echo -e "${YELLOW}⚠️  Для тестирования нужны:${NC}"
echo "CUSTOMER_TOKEN - токен клиента"
echo "ENGINEER_TOKEN - токен инженера"
echo "Существующие: Offer ID=5, Request ID=9, Machine ID=8"

echo ""
echo -e "${PURPLE}🎯 Шаг 1: Customer принимает предложение${NC}"
cat << 'EOF'
curl -X POST \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  "http://localhost:8080/api/v1/offers/5/accept"

# Ожидаемый результат:
# {"message": "Offer accepted successfully"}
# 
# Автоматически происходит:
# - Offer ID=5 → status: "accepted"
# - Request ID=9 → status: "active"
# - Остальные offers для Request ID=9 → status: "rejected"
EOF

echo ""
echo -e "${PURPLE}🎯 Шаг 2: Engineer отправляет сообщение о начале работы${NC}"
cat << 'EOF'
curl -X POST \
  -H "Authorization: Bearer $ENGINEER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "request_id": 9,
    "receiver_id": 1,
    "content": "Начинаю работу завтра в 9:00. Подготовьте машину к ремонту.",
    "attachments": []
  }' \
  "http://localhost:8080/api/v1/messages"
EOF

echo ""
echo -e "${PURPLE}🎯 Шаг 2.1: Engineer загружает фото процесса работы${NC}"
cat << 'EOF'
# Загрузка фото начала работы
curl -X POST \
  -H "Authorization: Bearer $ENGINEER_TOKEN" \
  -F "file=@repair_start.jpg" \
  -F "entity_type=request" \
  -F "entity_id=9" \
  -F "description=Начало работы - демонтаж старых деталей" \
  "http://localhost:8080/api/v1/files"

# Загрузка фото процесса
curl -X POST \
  -H "Authorization: Bearer $ENGINEER_TOKEN" \
  -F "file=@repair_progress.jpg" \
  -F "entity_type=request" \
  -F "entity_id=9" \
  -F "description=Установка новых подшипников" \
  "http://localhost:8080/api/v1/files"
EOF

echo ""
echo -e "${PURPLE}🎯 Шаг 3: Engineer завершает заявку${NC}"
cat << 'EOF'
curl -X PUT \
  -H "Authorization: Bearer $ENGINEER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"status": "completed"}' \
  "http://localhost:8080/api/v1/requests/9/status"

# Ожидаемый результат:
# {"message": "Request status updated successfully"}
# Request ID=9 → status: "completed"
EOF

echo ""
echo -e "${PURPLE}🎯 Шаг 3.1: Engineer уведомляет о завершении${NC}"
cat << 'EOF'
curl -X POST \
  -H "Authorization: Bearer $ENGINEER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "request_id": 9,
    "receiver_id": 1,
    "content": "Ремонт завершен! Машина готова к работе. Пожалуйста, проверьте качество работы.",
    "attachments": []
  }' \
  "http://localhost:8080/api/v1/messages"
EOF

echo ""
echo -e "${PURPLE}🎯 Шаг 4: Customer подтверждает оказанную услугу${NC}"
cat << 'EOF'
curl -X POST \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "request_id": 9,
    "receiver_id": 12,
    "content": "Спасибо за качественную работу! Машина работает отлично. Подтверждаю выполнение услуги.",
    "attachments": []
  }' \
  "http://localhost:8080/api/v1/messages"
EOF

echo ""
echo -e "${PURPLE}🎯 Шаг 4.1: Customer оставляет отзыв${NC}"
cat << 'EOF'
curl -X POST \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "request_id": 9,
    "receiver_id": 12,
    "content": "Оценка: 5/5 звезд. Работа выполнена профессионально, в срок. Рекомендую!",
    "attachments": []
  }' \
  "http://localhost:8080/api/v1/messages"
EOF

echo ""
echo -e "${PURPLE}🎯 Шаг 5: Engineer создает Repair History с feedback${NC}"
cat << 'EOF'
curl -X POST \
  -H "Authorization: Bearer $ENGINEER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "request_id": 9,
    "machine_id": 8,
    "offer_id": 5,
    "title": "Замена подшипников шпинделя CNC станка",
    "description": "Полная замена изношенных подшипников шпинделя, балансировка, настройка и тестирование",
    "priority": "high",
    "start_date": "2025-09-25T06:02:00Z",
    "estimated_duration": 65,
    "cost": 300000,
    "parts_used": ["Подшипники NSK 7020", "Уплотнители", "Смазка Shell Gadus"],
    "work_performed": "1. Демонтаж старого шпинделя\n2. Замена подшипников\n3. Балансировка\n4. Сборка и настройка\n5. Тестирование",
    "issues": "Обнаружен дополнительный износ уплотнителей",
    "resolution": "Заменены все уплотнители, проведена дополнительная смазка",
    "customer_feedback": "Клиент очень доволен качеством работы. Машина работает тише и точнее чем раньше. Подтвердил выполнение услуги.",
    "attachments": [
      "repair/2025/09/23/9/before_repair.jpg",
      "repair/2025/09/23/9/during_repair.jpg", 
      "repair/2025/09/23/9/after_repair.jpg"
    ]
  }' \
  "http://localhost:8080/api/v1/repair-histories"

# Ожидаемый результат: Repair History создана с ID (например, 15)
EOF

echo ""
echo -e "${PURPLE}🎯 Шаг 6: Engineer завершает Repair History${NC}"
cat << 'EOF'
# Предполагаем, что Repair History создана с ID=15
curl -X POST \
  -H "Authorization: Bearer $ENGINEER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "actual_duration": 48,
    "quality_rating": 5,
    "customer_feedback": "Отличная работа! Машина работает как новая. Спасибо за профессионализм!"
  }' \
  "http://localhost:8080/api/v1/repair-histories/15/complete"

# Ожидаемый результат:
# {"message": "Repair completed successfully"}
# Repair History → status: "completed", end_date установлена
EOF

echo ""
echo -e "${BLUE}🔍 Проверка финального состояния:${NC}"
cat << 'EOF'
# 1. Проверить статус заявки
curl -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  "http://localhost:8080/api/v1/requests/9"
# Ожидаемо: status: "completed"

# 2. Проверить статус предложения
curl -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  "http://localhost:8080/api/v1/offers/5"
# Ожидаемо: status: "accepted"

# 3. Проверить repair history
curl -H "Authorization: Bearer $ENGINEER_TOKEN" \
  "http://localhost:8080/api/v1/repair-histories/15"
# Ожидаемо: status: "completed", end_date установлена

# 4. Проверить все сообщения по заявке
curl -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  "http://localhost:8080/api/v1/requests/9/messages"
# Ожидаемо: полная история общения

# 5. Проверить все repair histories для машины
curl -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  "http://localhost:8080/api/v1/repair-histories?machine_id=8"
# Ожидаемо: список всех ремонтов машины
EOF

echo ""
echo -e "${GREEN}🎉 Итоговый результат workflow:${NC}"
echo -e "${GREEN}✅ Request → статус COMPLETED${NC}"
echo -e "${GREEN}✅ Offer → статус ACCEPTED${NC}"
echo -e "${GREEN}✅ Repair History → создана и завершена${NC}"
echo -e "${GREEN}✅ Customer feedback → сохранен${NC}"
echo -e "${GREEN}✅ Коммуникация → полная история${NC}"

echo ""
echo -e "${BLUE}💡 Автоматическое тестирование (если есть токены):${NC}"
if [ ! -z "$CUSTOMER_TOKEN" ] && [ ! -z "$ENGINEER_TOKEN" ]; then
    echo "Запуск автоматического тестирования..."
    
    echo "1. Принятие предложения..."
    ACCEPT_RESULT=$(curl -s -X POST \
        -H "Authorization: Bearer $CUSTOMER_TOKEN" \
        "$BASE_URL/offers/5/accept")
    
    if echo "$ACCEPT_RESULT" | grep -q "successfully"; then
        echo -e "${GREEN}✅ Предложение принято${NC}"
    else
        echo -e "${YELLOW}⚠️  Результат принятия: $ACCEPT_RESULT${NC}"
    fi
    
    echo "2. Проверка статуса заявки..."
    REQUEST_STATUS=$(curl -s -H "Authorization: Bearer $CUSTOMER_TOKEN" \
        "$BASE_URL/requests/9" | jq -r '.status' 2>/dev/null || echo "unknown")
    echo "Статус заявки: $REQUEST_STATUS"
    
else
    echo -e "${YELLOW}⚠️  CUSTOMER_TOKEN и ENGINEER_TOKEN не установлены${NC}"
    echo "Установите токены для автоматического тестирования:"
    echo "export CUSTOMER_TOKEN='your_customer_token'"
    echo "export ENGINEER_TOKEN='your_engineer_token'"
fi

echo ""
echo -e "${PURPLE}🔌 WebSocket Chat Testing${NC}"
echo "========================="

if [ "$CUSTOMER_TOKEN" != "" ] && [ "$ENGINEER_TOKEN" != "" ]; then
    echo -e "${BLUE}📊 Проверка статистики WebSocket подключений...${NC}"
    WS_STATS=$(curl -s -H "Authorization: Bearer $CUSTOMER_TOKEN" \
        "$BASE_URL/ws/stats?request_id=9" | jq -r '.stats.total_connections' 2>/dev/null || echo "0")
    echo "Активных WebSocket подключений: $WS_STATS"

    echo ""
    echo -e "${YELLOW}🔌 WebSocket подключение:${NC}"
    echo "URL: ws://localhost:8080/api/v1/ws/chat/9"
    echo "Headers: Authorization: Bearer <your_token>"
    echo ""
    echo -e "${YELLOW}📱 JavaScript пример:${NC}"
    echo "const ws = new WebSocket('ws://localhost:8080/api/v1/ws/chat/9', [], {"
    echo "  headers: { 'Authorization': 'Bearer $CUSTOMER_TOKEN' }"
    echo "});"
    echo ""
    echo "ws.onmessage = (event) => {"
    echo "  const message = JSON.parse(event.data);"
    echo "  console.log('Received:', message);"
    echo "};"
    echo ""
    echo "// Отправка сообщения"
    echo "ws.send(JSON.stringify({"
    echo "  type: 'chat',"
    echo "  data: { content: 'Hello from WebSocket!' }"
    echo "}));"
else
    echo -e "${YELLOW}⚠️  Установите токены для тестирования WebSocket${NC}"
fi

echo ""
echo -e "${GREEN}🎯 Workflow + WebSocket Chat готов к использованию!${NC}"
echo ""
echo -e "${BLUE}📚 Документация:${NC}"
echo "• docs/COMPLETE_WORKFLOW_FLOW.md - подробное описание + WebSocket"
echo "• docs/WEBSOCKET_CHAT_IMPLEMENTATION.md - WebSocket документация"
echo "• docs/WEBSOCKET_IMPLEMENTATION_SUMMARY.md - краткая сводка WebSocket"
echo "• docs/API_OFFERS.md - API предложений"
echo "• docs/API_REPAIR_HISTORY.md - API истории ремонтов"
echo "• docs/API_MESSAGES.md - API сообщений"
echo ""
echo -e "${BLUE}🧪 Дополнительные тесты:${NC}"
echo "• ./test_websocket_chat.sh - тестирование WebSocket чата"
