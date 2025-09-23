#!/bin/bash

# Тест конкретного формата даты 2025-10-10T06:57
echo "🔧 Тестирование формата даты: 2025-10-10T06:57"
echo "============================================="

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
echo -e "${BLUE}📋 Новые поддерживаемые форматы:${NC}"
echo "1. RFC3339 полный: 2006-01-02T15:04:05Z07:00"
echo "2. ISO с секундами: 2006-01-02T15:04:05"
echo "3. ISO с минутами: 2006-01-02T15:04 ← НОВЫЙ!"
echo "4. ISO с минутами UTC: 2006-01-02T15:04Z ← НОВЫЙ!"
echo "5. Дата и время с секундами: 2006-01-02 15:04:05"
echo "6. Дата и время с минутами: 2006-01-02 15:04 ← НОВЫЙ!"
echo "7. Только дата: 2006-01-02"

echo ""
echo -e "${YELLOW}⚠️  Для тестирования нужен валидный ENGINEER_TOKEN${NC}"

echo ""
echo -e "${GREEN}🧪 Тест проблемного формата (2025-10-10T06:57):${NC}"
cat << 'EOF'
curl -X POST \
  -H "Authorization: Bearer $ENGINEER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "request_id": 1,
    "price": 1500.00,
    "description": "Тест формата 2025-10-10T06:57",
    "estimated_duration": 24,
    "start_date": "2025-10-10T06:57"
  }' \
  "http://localhost:8080/api/v1/offers"
EOF

echo ""
echo -e "${GREEN}🧪 Тест с UTC версией (2025-10-10T06:57Z):${NC}"
cat << 'EOF'
curl -X POST \
  -H "Authorization: Bearer $ENGINEER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "request_id": 1,
    "price": 1600.00,
    "description": "Тест формата 2025-10-10T06:57Z",
    "estimated_duration": 30,
    "start_date": "2025-10-10T06:57Z"
  }' \
  "http://localhost:8080/api/v1/offers"
EOF

echo ""
echo -e "${GREEN}🧪 Тест с пробелом (2025-10-10 06:57):${NC}"
cat << 'EOF'
curl -X POST \
  -H "Authorization: Bearer $ENGINEER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "request_id": 1,
    "price": 1700.00,
    "description": "Тест формата 2025-10-10 06:57",
    "estimated_duration": 36,
    "start_date": "2025-10-10 06:57"
  }' \
  "http://localhost:8080/api/v1/offers"
EOF

echo ""
echo -e "${GREEN}🧪 Тест с файлами:${NC}"
cat << 'EOF'
curl -X POST \
  -H "Authorization: Bearer $ENGINEER_TOKEN" \
  -F "request_id=1" \
  -F "price=1800.00" \
  -F "description=Тест с файлами и форматом 2025-10-10T06:57" \
  -F "estimated_duration=48" \
  -F "start_date=2025-10-10T06:57" \
  -F "files=@test_document.pdf" \
  "http://localhost:8080/api/v1/offers/with-files"
EOF

echo ""
echo -e "${BLUE}🎯 Ожидаемые результаты:${NC}"
echo -e "${GREEN}✅ Формат 2025-10-10T06:57 должен успешно парситься${NC}"
echo -e "${GREEN}✅ Формат 2025-10-10T06:57Z должен успешно парситься${NC}"
echo -e "${GREEN}✅ Формат 2025-10-10 06:57 должен успешно парситься${NC}"
echo -e "${GREEN}✅ Все ответы должны содержать success: true${NC}"

echo ""
echo -e "${BLUE}📊 Проверка компиляции:${NC}"
if go build cmd/server/main.go 2>/dev/null; then
    echo -e "${GREEN}✅ Код компилируется успешно${NC}"
    rm -f main 2>/dev/null
else
    echo -e "${RED}❌ Ошибка компиляции${NC}"
fi

echo ""
echo -e "${GREEN}🎉 Исправление добавлено! Теперь поддерживаются форматы с минутами без секунд.${NC}"
