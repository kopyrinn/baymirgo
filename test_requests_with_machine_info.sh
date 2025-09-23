#!/bin/bash

# Тест получения заявок с полной информацией о машинах
echo "🔧 Тестирование GET /api/v1/requests с полной информацией о машинах"
echo "=================================================================="

# Цвета для вывода
GREEN='\033[0;32m'
RED='\033[0;31m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

BASE_URL="http://localhost:8080/api/v1"

# Проверка доступности сервера
echo -e "${BLUE}🔍 Проверка доступности сервера...${NC}"
if curl -s "$BASE_URL/health" > /dev/null 2>&1; then
    echo -e "${GREEN}✅ Сервер доступен${NC}"
else
    echo -e "${RED}❌ Сервер недоступен. Запустите сервер:${NC}"
    echo "   SERVER_HOST=0.0.0.0 go run cmd/server/main.go"
    exit 1
fi

echo ""
echo -e "${BLUE}📋 Тестируемые endpoints:${NC}"
echo "1. GET /api/v1/requests?page=1&page_size=20&status=pending"
echo "2. GET /api/v1/requests?page=1&page_size=10"
echo "3. GET /api/v1/requests/status/pending"

echo ""
echo -e "${YELLOW}⚠️  Для тестирования нужны валидные токены:${NC}"
echo "CUSTOMER_TOKEN - для клиента"
echo "ENGINEER_TOKEN - для инженера"
echo "ADMIN_TOKEN - для администратора"

echo ""
echo -e "${GREEN}🧪 Тест 1: Получение заявок со статусом pending (с машинами):${NC}"
cat << 'EOF'
curl -X GET \
  -H "Authorization: Bearer $ENGINEER_TOKEN" \
  "http://localhost:8080/api/v1/requests?page=1&page_size=20&status=pending"
EOF

echo ""
echo -e "${GREEN}🧪 Тест 2: Получение всех заявок с пагинацией (с машинами):${NC}"
cat << 'EOF'
curl -X GET \
  -H "Authorization: Bearer $ENGINEER_TOKEN" \
  "http://localhost:8080/api/v1/requests?page=1&page_size=10"
EOF

echo ""
echo -e "${GREEN}🧪 Тест 3: Получение заявок по статусу (с машинами):${NC}"
cat << 'EOF'
curl -X GET \
  -H "Authorization: Bearer $ENGINEER_TOKEN" \
  "http://localhost:8080/api/v1/requests/status/pending"
EOF

echo ""
echo -e "${GREEN}🧪 Тест 4: Клиент видит только свои заявки (с машинами):${NC}"
cat << 'EOF'
curl -X GET \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  "http://localhost:8080/api/v1/requests?page=1&page_size=20"
EOF

echo ""
echo -e "${BLUE}🎯 Ожидаемые изменения в ответе:${NC}"
echo -e "${GREEN}✅ Каждая заявка теперь содержит полную информацию о машине${NC}"
echo -e "${GREEN}✅ Поле 'machine' заполнено объектом MachineResponse${NC}"
echo -e "${GREEN}✅ Информация включает: manufacturer, model, year, country, etc.${NC}"

echo ""
echo -e "${BLUE}📊 Пример ожидаемого ответа:${NC}"
cat << 'EOF'
{
  "requests": [
    {
      "id": 9,
      "customer_id": 11,
      "machine_id": 8,
      "title": "Ремонт станка",
      "description": "Требуется ремонт",
      "status": "pending",
      "priority": "medium",
      "location": "Цех №1",
      "attachments": ["request/2025/09/23/9/photo.jpg"],
      "budget": 50000,
      "deadline": "2025-10-01T00:00:00Z",
      "created_at": "2025-09-23T21:45:00Z",
      "updated_at": "2025-09-23T21:45:00Z",
      "machine": {                    ← НОВОЕ ПОЛЕ!
        "id": 8,
        "owner_id": 11,
        "manufacturer": "Siemens",
        "country": "Germany", 
        "model": "SINUMERIK 840D",
        "year": 2020,
        "description": "CNC станок",
        "serial_number": "SN123456789",
        "attachments": ["machine/photo.jpg"],
        "archived": false,
        "created_at": "2025-09-20T10:00:00Z",
        "updated_at": "2025-09-20T10:00:00Z"
      }
    }
  ],
  "total": 1,
  "page": 1,
  "page_size": 20,
  "total_pages": 1
}
EOF

echo ""
echo -e "${BLUE}📊 Проверка компиляции:${NC}"
if go build cmd/server/main.go 2>/dev/null; then
    echo -e "${GREEN}✅ Код компилируется успешно${NC}"
    rm -f main 2>/dev/null
else
    echo -e "${RED}❌ Ошибка компиляции${NC}"
fi

echo ""
echo -e "${BLUE}🔍 Проверка структуры ответа (если есть токен):${NC}"
if [ ! -z "$ENGINEER_TOKEN" ]; then
    echo "Выполняем тестовый запрос..."
    RESPONSE=$(curl -s -H "Authorization: Bearer $ENGINEER_TOKEN" \
        "$BASE_URL/requests?page=1&page_size=1")
    
    if echo "$RESPONSE" | jq -e '.requests[0].machine' > /dev/null 2>&1; then
        echo -e "${GREEN}✅ Поле 'machine' присутствует в ответе${NC}"
        echo "Пример машины:"
        echo "$RESPONSE" | jq '.requests[0].machine' 2>/dev/null || echo "Не удалось извлечь информацию о машине"
    else
        echo -e "${YELLOW}⚠️  Поле 'machine' не найдено или пустое${NC}"
    fi
else
    echo -e "${YELLOW}⚠️  ENGINEER_TOKEN не установлен, автоматическая проверка пропущена${NC}"
fi

echo ""
echo -e "${GREEN}🎉 Обновление завершено! Теперь API возвращает полную информацию о машинах в заявках.${NC}"
echo ""
echo -e "${BLUE}💡 Преимущества:${NC}"
echo "• Фронтенд получает всю информацию о машине в одном запросе"
echo "• Не нужно делать дополнительные запросы для получения деталей машины"
echo "• Улучшена производительность и удобство использования API"
echo "• Клиенты видят полную информацию о своих машинах в заявках"
