#!/bin/bash
# DoH Server 一键部署脚本

set -e

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

echo "========================================="
echo "DoH Server 部署向导"
echo "========================================="

# 检查 gcloud
if ! command -v gcloud &> /dev/null; then
    echo -e "${RED}错误: 请先安装 Google Cloud SDK${NC}"
    echo "https://cloud.google.com/sdk/docs/install"
    exit 1
fi

# 选择部署方式
echo ""
echo "1) Cloud Run (推荐)"
echo "2) App Engine"
echo "3) 本地 Docker"
echo "4) 本地运行"
read -p "选择 [1-4]: " choice

case $choice in
    1)
        PROJECT_ID=$(gcloud config get-value project)
        if [ -z "$PROJECT_ID" ]; then
            echo -e "${RED}未设置项目，请运行: gcloud config set project PROJECT_ID${NC}"
            exit 1
        fi

        read -p "区域 [asia-east1]: " REGION
        REGION=${REGION:-asia-east1}
        read -p "服务名 [doh-server]: " SERVICE
        SERVICE=${SERVICE:-doh-server}

        echo -e "${YELLOW}构建镜像...${NC}"
        gcloud builds submit --tag gcr.io/$PROJECT_ID/$SERVICE

        echo -e "${YELLOW}部署服务...${NC}"
        gcloud run deploy $SERVICE \
            --image gcr.io/$PROJECT_ID/$SERVICE \
            --region $REGION \
            --allow-unauthenticated \
            --memory 256Mi \
            --max-instances 10

        echo -e "${GREEN}完成！${NC}"
        gcloud run services describe $SERVICE --region $REGION --format='value(status.url)'
        ;;

    2)
        gcloud app deploy app.yaml --quiet
        echo -e "${GREEN}完成！${NC}"
        gcloud app browse
        ;;

    3)
        docker build -t doh-server .
        echo -e "${GREEN}镜像构建完成！${NC}"
        echo "运行: docker run -p 8080:8080 doh-server"
        ;;

    4)
        if ! command -v go &> /dev/null; then
            echo -e "${RED}请先安装 Go${NC}"
            exit 1
        fi
        echo -e "${GREEN}启动服务...${NC}"
        echo "访问 http://localhost:8080"
        go run main.go
        ;;

    *)
        echo -e "${RED}无效选项${NC}"
        exit 1
        ;;
esac
