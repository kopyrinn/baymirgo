#!/bin/bash

# Тест логики доступа к файлам Request'а
# Этот скрипт демонстрирует правильную работу доступа к файлам

echo "🔐 Тестирование логики доступа к файлам Request'а"
echo "=================================================="

# Цвета для вывода
GREEN='\033[0;32m'
RED='\033[0;31m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

BASE_URL="http://localhost:8080/api/v1"

echo -e "${BLUE}📋 Сценарий тестирования:${NC}"
echo "1. Customer создает Request с файлами"
echo "2. Engineer просматривает файлы Request'а ✅"
echo "3. Другой Customer пытается посмотреть файлы ❌"
echo "4. Admin может видеть все файлы ✅"
echo ""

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
echo -e "${BLUE}🎯 Тестовые токены (примеры):${NC}"
echo "CUSTOMER_TOKEN=\"eyJ0eXAiOiJKV1QiLCJhbGciOiJIUzI1NiJ9...\""
echo "ENGINEER_TOKEN=\"eyJ0eXAiOiJKV1QiLCJhbGciOiJIUzI1NiJ9...\""
echo "OTHER_CUSTOMER_TOKEN=\"eyJ0eXAiOiJKV1QiLCJhbGciOiJIUzI1NiJ9...\""
echo "ADMIN_TOKEN=\"eyJ0eXAiOiJKV1QiLCJhbGciOiJIUzI1NiJ9...\""

echo ""
echo -e "${BLUE}📝 Для полного тестирования выполните:${NC}"

echo ""
echo -e "${GREEN}1. Создание Request с файлами (Customer):${NC}"
cat << 'EOF'
curl -X POST \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  -F "machine_id=1" \
  -F "description=Станок не работает, нужен ремонт" \
  -F "priority=high" \
  -F "files=@test_image.jpg" \
  -F "files=@error_log.txt" \
  "http://localhost:8080/api/v1/requests/with-files"
EOF

echo ""
echo -e "${GREEN}2. Просмотр файлов Request'а (Engineer - ДОЛЖЕН РАБОТАТЬ):${NC}"
cat << 'EOF'
curl -H "Authorization: Bearer $ENGINEER_TOKEN" \
  "http://localhost:8080/api/v1/files/serve/request/2025/09/23/15/test_image.jpg"
EOF

echo ""
echo -e "${RED}3. Попытка просмотра файлов другим Customer (ДОЛЖЕН БЛОКИРОВАТЬСЯ):${NC}"
cat << 'EOF'
curl -H "Authorization: Bearer $OTHER_CUSTOMER_TOKEN" \
  "http://localhost:8080/api/v1/files/serve/request/2025/09/23/15/test_image.jpg"
EOF

echo ""
echo -e "${GREEN}4. Просмотр файлов Admin'ом (ДОЛЖЕН РАБОТАТЬ):${NC}"
cat << 'EOF'
curl -H "Authorization: Bearer $ADMIN_TOKEN" \
  "http://localhost:8080/api/v1/files/serve/request/2025/09/23/15/test_image.jpg"
EOF

echo ""
echo -e "${BLUE}🎯 Ожидаемые результаты:${NC}"
echo -e "${GREEN}✅ Customer может создать Request с файлами${NC}"
echo -e "${GREEN}✅ Engineer может просматривать файлы Request'а${NC}"
echo -e "${RED}❌ Другой Customer получает 403 Forbidden${NC}"
echo -e "${GREEN}✅ Admin может просматривать все файлы${NC}"

echo ""
echo -e "${BLUE}📊 Логика доступа реализована в:${NC}"
echo "- internal/usecases/file_usecase.go:canAccessRequestFiles()"
echo "- internal/handlers/file.go:ServeFileByPath()"

echo ""
echo -e "${GREEN}🎉 Теперь Engineer'ы могут видеть файлы Request'ов для создания качественных предложений!${NC}"
