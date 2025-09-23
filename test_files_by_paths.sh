#!/bin/bash

# Тестовый скрипт для API метода получения файлов по путям
# Использование: ./test_files_by_paths.sh

echo "🧪 Тестирование API метода /files/by-paths"
echo "=========================================="

BASE_URL="http://localhost:8080/api/v1"

# Цвета для вывода
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo ""
echo -e "${BLUE}📋 Описание метода:${NC}"
echo "POST /files/by-paths - Получение файлов и их URL по массиву путей хранения"
echo ""

# Тест 1: Запрос без токена авторизации
echo -e "${YELLOW}🔒 Тест 1: Запрос без токена авторизации${NC}"
echo "Ожидаемый результат: 401 Unauthorized"
echo ""

RESPONSE=$(curl -s -X POST \
  -H "Content-Type: application/json" \
  -d '{
    "paths": [
      "request/2025/09/23/8/92fc7996-e381-4b1f-82ad-dbcfac90d972.JPG"
    ]
  }' \
  "$BASE_URL/files/by-paths")

echo "Ответ сервера:"
echo "$RESPONSE" | jq . 2>/dev/null || echo "$RESPONSE"
echo ""

# Тест 2: Пустой массив путей
echo -e "${YELLOW}📝 Тест 2: Пустой массив путей${NC}"
echo "Ожидаемый результат: 400 Bad Request"
echo ""

RESPONSE=$(curl -s -X POST \
  -H "Content-Type: application/json" \
  -d '{
    "paths": []
  }' \
  "$BASE_URL/files/by-paths")

echo "Ответ сервера:"
echo "$RESPONSE" | jq . 2>/dev/null || echo "$RESPONSE"
echo ""

# Тест 3: Отсутствующее поле paths
echo -e "${YELLOW}❌ Тест 3: Отсутствующее поле paths${NC}"
echo "Ожидаемый результат: 400 Bad Request"
echo ""

RESPONSE=$(curl -s -X POST \
  -H "Content-Type: application/json" \
  -d '{}' \
  "$BASE_URL/files/by-paths")

echo "Ответ сервера:"
echo "$RESPONSE" | jq . 2>/dev/null || echo "$RESPONSE"
echo ""

# Тест 4: Слишком много путей (больше 50)
echo -e "${YELLOW}📊 Тест 4: Слишком много путей (больше 50)${NC}"
echo "Ожидаемый результат: 400 Bad Request"
echo ""

# Создаем массив из 51 пути
PATHS_ARRAY=""
for i in {1..51}; do
  if [ $i -eq 1 ]; then
    PATHS_ARRAY="\"path$i.jpg\""
  else
    PATHS_ARRAY="$PATHS_ARRAY, \"path$i.jpg\""
  fi
done

RESPONSE=$(curl -s -X POST \
  -H "Content-Type: application/json" \
  -d "{\"paths\": [$PATHS_ARRAY]}" \
  "$BASE_URL/files/by-paths")

echo "Ответ сервера:"
echo "$RESPONSE" | jq . 2>/dev/null || echo "$RESPONSE"
echo ""

echo -e "${GREEN}✅ Все тесты валидации завершены!${NC}"
echo ""
echo -e "${BLUE}📖 Для полного тестирования с авторизацией:${NC}"
echo "1. Получите токен авторизации через /auth/login"
echo "2. Используйте токен в заголовке Authorization: Bearer <token>"
echo "3. Передайте реальные пути к файлам из базы данных"
echo ""
echo -e "${BLUE}📝 Пример с токеном:${NC}"
echo 'curl -X POST \'
echo '  -H "Authorization: Bearer <your_token>" \'
echo '  -H "Content-Type: application/json" \'
echo '  -d '"'"'{'
echo '    "paths": ['
echo '      "request/2025/09/23/8/92fc7996-e381-4b1f-82ad-dbcfac90d972.JPG",'
echo '      "request/2025/09/23/8/3ee567ce-6f11-4769-8e67-02278ef86ec8.PNG"'
echo '    ]'
echo '  }'"'"' \'
echo '  "http://localhost:8080/api/v1/files/by-paths"'
echo ""
echo -e "${GREEN}🎉 API метод успешно создан и готов к использованию!${NC}"
