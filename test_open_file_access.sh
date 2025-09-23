#!/bin/bash

# Тест открытого доступа к файлам для всех авторизованных пользователей
echo "🔓 Тестирование открытого доступа к файлам"
echo "=========================================="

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
echo -e "${BLUE}📋 Изменения в доступе к файлам:${NC}"
echo "• ДО: Ограниченный доступ по ролям и владению"
echo "• ПОСЛЕ: Открытый доступ для всех авторизованных пользователей"

echo ""
echo -e "${YELLOW}⚠️  Для тестирования нужны валидные токены:${NC}"
echo "CUSTOMER_TOKEN - для клиента"
echo "ENGINEER_TOKEN - для инженера"
echo "ADMIN_TOKEN - для администратора"

echo ""
echo -e "${GREEN}🧪 Тест 1: Получение списка всех файлов (любой пользователь):${NC}"
cat << 'EOF'
# Клиент может видеть все файлы
curl -X GET \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  "http://localhost:8080/api/v1/files?page=1&page_size=20"

# Инженер может видеть все файлы
curl -X GET \
  -H "Authorization: Bearer $ENGINEER_TOKEN" \
  "http://localhost:8080/api/v1/files?page=1&page_size=20"
EOF

echo ""
echo -e "${GREEN}🧪 Тест 2: Получение файлов по типу сущности:${NC}"
cat << 'EOF'
# Файлы машин - доступны всем
curl -X GET \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  "http://localhost:8080/api/v1/files?entity_type=machine"

# Файлы заявок - доступны всем
curl -X GET \
  -H "Authorization: Bearer $ENGINEER_TOKEN" \
  "http://localhost:8080/api/v1/files?entity_type=request"

# Файлы предложений - доступны всем
curl -X GET \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  "http://localhost:8080/api/v1/files?entity_type=offer"
EOF

echo ""
echo -e "${GREEN}🧪 Тест 3: Получение файлов по путям (массовый доступ):${NC}"
cat << 'EOF'
curl -X POST \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "paths": [
      "machine/2025/09/23/1/photo1.jpg",
      "request/2025/09/23/9/problem.jpg",
      "offer/2025/09/23/5/repair_plan.pdf"
    ]
  }' \
  "http://localhost:8080/api/v1/files/by-paths"
EOF

echo ""
echo -e "${GREEN}🧪 Тест 4: Прямой доступ к файлу по ID:${NC}"
cat << 'EOF'
# Любой авторизованный пользователь может получить любой файл
curl -X GET \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  "http://localhost:8080/api/v1/files/1"

curl -X GET \
  -H "Authorization: Bearer $ENGINEER_TOKEN" \
  "http://localhost:8080/api/v1/files/5"
EOF

echo ""
echo -e "${GREEN}🧪 Тест 5: Скачивание файла напрямую:${NC}"
cat << 'EOF'
# Прямое скачивание файла (если путь известен)
curl -X GET \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  "http://localhost:8080/files/machine/2025/09/23/1/photo.jpg"

curl -X GET \
  -H "Authorization: Bearer $ENGINEER_TOKEN" \
  "http://localhost:8080/files/offer/2025/09/23/5/repair_plan.pdf"
EOF

echo ""
echo -e "${BLUE}🎯 Ожидаемые результаты:${NC}"
echo -e "${GREEN}✅ Все авторизованные пользователи могут видеть все файлы${NC}"
echo -e "${GREEN}✅ Нет ограничений по ролям или владению${NC}"
echo -e "${GREEN}✅ Клиенты могут видеть файлы инженеров и наоборот${NC}"
echo -e "${GREEN}✅ Доступ есть только у пользователей с валидными токенами${NC}"
echo -e "${RED}❌ Неавторизованные запросы должны возвращать 401${NC}"

echo ""
echo -e "${BLUE}📊 Тест неавторизованного доступа (должен вернуть 401):${NC}"
cat << 'EOF'
curl -X GET \
  "http://localhost:8080/api/v1/files?page=1&page_size=10"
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
echo -e "${BLUE}🔍 Автоматическая проверка (если есть токен):${NC}"
if [ ! -z "$CUSTOMER_TOKEN" ]; then
    echo "Тестируем доступ клиента к файлам..."
    RESPONSE=$(curl -s -H "Authorization: Bearer $CUSTOMER_TOKEN" \
        "$BASE_URL/files?page=1&page_size=5")
    
    if echo "$RESPONSE" | jq -e '.files' > /dev/null 2>&1; then
        echo -e "${GREEN}✅ Клиент может получить список файлов${NC}"
        FILE_COUNT=$(echo "$RESPONSE" | jq '.files | length' 2>/dev/null || echo "0")
        echo "Количество файлов в ответе: $FILE_COUNT"
    else
        echo -e "${YELLOW}⚠️  Неожиданный формат ответа или ошибка доступа${NC}"
        echo "Ответ: $RESPONSE"
    fi
else
    echo -e "${YELLOW}⚠️  CUSTOMER_TOKEN не установлен, автоматическая проверка пропущена${NC}"
fi

echo ""
echo -e "${BLUE}🔍 Проверка неавторизованного доступа:${NC}"
UNAUTH_RESPONSE=$(curl -s -w "%{http_code}" "$BASE_URL/files?page=1&page_size=1" -o /dev/null)
if [ "$UNAUTH_RESPONSE" = "401" ]; then
    echo -e "${GREEN}✅ Неавторизованный доступ правильно блокируется (401)${NC}"
else
    echo -e "${RED}❌ Неавторизованный доступ не блокируется (код: $UNAUTH_RESPONSE)${NC}"
fi

echo ""
echo -e "${GREEN}🎉 Открытый доступ к файлам настроен!${NC}"
echo ""
echo -e "${BLUE}💡 Что изменилось:${NC}"
echo "• Все авторизованные пользователи могут просматривать все файлы"
echo "• Убраны ограничения по ролям и владению файлами"
echo "• Упрощена логика доступа - нужен только валидный токен"
echo "• Неавторизованные пользователи по-прежнему не имеют доступа"

echo ""
echo -e "${YELLOW}⚠️  Важно:${NC}"
echo "• Это открывает доступ ко всем файлам для всех авторизованных пользователей"
echo "• Убедитесь, что это соответствует требованиям безопасности"
echo "• При необходимости можно вернуть ограничения позже"
