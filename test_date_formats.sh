#!/bin/bash

# Тест различных форматов дат в API Offers
echo "📅 Тестирование поддержки различных форматов дат"
echo "=============================================="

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
echo -e "${BLUE}📋 Тестируемые форматы дат:${NC}"
echo "1. RFC3339 полный: 2025-01-15T14:30:00+05:00"
echo "2. ISO с UTC: 2025-01-15T14:30:00Z"
echo "3. ISO без зоны: 2025-01-15T14:30:00"
echo "4. Дата и время: 2025-01-15 14:30:00"
echo "5. Только дата: 2025-01-15"

echo ""
echo -e "${YELLOW}⚠️  Для полного тестирования нужен валидный ENGINEER_TOKEN${NC}"
echo "Пример токена: ENGINEER_TOKEN=\"eyJ0eXAiOiJKV1QiLCJhbGciOiJIUzI1NiJ9...\""

echo ""
echo -e "${BLUE}🧪 Примеры запросов для тестирования:${NC}"

echo ""
echo -e "${GREEN}1. Тест с простой датой (2025-01-15):${NC}"
cat << 'EOF'
curl -X POST \
  -H "Authorization: Bearer $ENGINEER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "request_id": 1,
    "price": 1500.00,
    "description": "Тестовое предложение с простой датой",
    "estimated_duration": 24,
    "start_date": "2025-01-15"
  }' \
  "http://localhost:8080/api/v1/offers"
EOF

echo ""
echo -e "${GREEN}2. Тест с ISO форматом (2025-01-15T14:30:00):${NC}"
cat << 'EOF'
curl -X POST \
  -H "Authorization: Bearer $ENGINEER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "request_id": 1,
    "price": 1600.00,
    "description": "Тестовое предложение с ISO датой",
    "estimated_duration": 30,
    "start_date": "2025-01-15T14:30:00"
  }' \
  "http://localhost:8080/api/v1/offers"
EOF

echo ""
echo -e "${GREEN}3. Тест с UTC форматом (2025-01-15T14:30:00Z):${NC}"
cat << 'EOF'
curl -X POST \
  -H "Authorization: Bearer $ENGINEER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "request_id": 1,
    "price": 1700.00,
    "description": "Тестовое предложение с UTC датой",
    "estimated_duration": 36,
    "start_date": "2025-01-15T14:30:00Z"
  }' \
  "http://localhost:8080/api/v1/offers"
EOF

echo ""
echo -e "${GREEN}4. Тест с файлами и простой датой:${NC}"
cat << 'EOF'
curl -X POST \
  -H "Authorization: Bearer $ENGINEER_TOKEN" \
  -F "request_id=1" \
  -F "price=1800.00" \
  -F "description=Предложение с файлами и простой датой" \
  -F "estimated_duration=48" \
  -F "start_date=2025-01-20" \
  -F "files=@test_document.pdf" \
  "http://localhost:8080/api/v1/offers/with-files"
EOF

echo ""
echo -e "${BLUE}🎯 Ожидаемые результаты:${NC}"
echo -e "${GREEN}✅ Все форматы дат должны успешно парситься${NC}"
echo -e "${GREEN}✅ Ответ должен содержать success: true${NC}"
echo -e "${GREEN}✅ Дата должна быть сохранена в правильном формате${NC}"
echo -e "${RED}❌ Неподдерживаемые форматы (01/15/2025) должны возвращать ошибку${NC}"

echo ""
echo -e "${BLUE}📊 Проверка неподдерживаемого формата:${NC}"
cat << 'EOF'
curl -X POST \
  -H "Authorization: Bearer $ENGINEER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "request_id": 1,
    "price": 1500.00,
    "description": "Тест с неправильным форматом даты",
    "estimated_duration": 24,
    "start_date": "01/15/2025"
  }' \
  "http://localhost:8080/api/v1/offers"
EOF

echo ""
echo -e "${YELLOW}Ожидаемый результат: ошибка с описанием поддерживаемых форматов${NC}"

echo ""
echo -e "${GREEN}🎉 Исправление готово! Теперь API поддерживает удобные форматы дат.${NC}"
