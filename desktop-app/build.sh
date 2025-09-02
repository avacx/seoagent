#!/bin/bash

echo "🔨 构建 Go 后端..."

# 进入 Go 项目目录
cd ..

# 编译 Go 项目为可执行文件
go build -o desktop-app/src-tauri/binaries/xiaohongshu-publisher .

if [ $? -eq 0 ]; then
    echo "✅ Go 后端构建成功"
else
    echo "❌ Go 后端构建失败"
    exit 1
fi

# 返回桌面应用目录
cd desktop-app

echo "🎨 构建前端..."

# 安装依赖并构建
npm install
npm run tauri build

echo "🎉 桌面应用构建完成！"