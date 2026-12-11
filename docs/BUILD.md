echo 'export PATH="$HOME/go/bin:$PATH"' >> ~/.zshrc

## Сборка
# 1. Зависимости и сборка frontend
cd frontend
npm install
npm run type-check
npm run build
cd ..

# 2. Проверка backend
go test ./...

# 3. Сборка приложения
wails build -tags webkit2_41

# 4. Установка приложения и ярлыка
./build/install-desktop.sh