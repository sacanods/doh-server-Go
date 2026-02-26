# 贡献指南

感谢你对本项目的关注！我们欢迎各种形式的贡献。

## 如何贡献

### 报告问题

如果你发现了 bug 或有功能建议：

1. 检查 [Issues](../../issues) 是否已有相关讨论
2. 如果没有，创建新 Issue，包含：
   - 清晰的标题
   - 详细的问题描述或功能需求
   - 复现步骤（如果是 bug）
   - 期望行为 vs 实际行为
   - 环境信息（Go 版本、部署平台等）

### 提交代码

1. **Fork 仓库**
   ```bash
   git clone https://github.com/your-username/doh-server-go.git
   cd doh-server-go
   ```

2. **创建分支**
   ```bash
   git checkout -b feature/your-feature-name
   # 或
   git checkout -b fix/your-bug-fix
   ```

3. **编写代码**
   - 遵循现有代码风格
   - 添加必要的注释
   - 确保代码通过测试

4. **测试**
   ```bash
   go test -v
   go run main.go  # 本地验证
   ```

5. **提交**
   ```bash
   git add .
   git commit -m "feat: add some feature"
   # 或
   git commit -m "fix: resolve issue #123"
   ```

   提交信息格式：
   - `feat:` 新功能
   - `fix:` 修复 bug
   - `docs:` 文档更新
   - `style:` 代码格式调整
   - `refactor:` 重构
   - `perf:` 性能优化
   - `test:` 测试相关

6. **推送并创建 PR**
   ```bash
   git push origin feature/your-feature-name
   ```

   在 GitHub 上创建 Pull Request，说明：
   - 改动的内容和原因
   - 关联的 Issue（如有）
   - 测试情况

## 开发规范

### 代码风格

- 使用 `go fmt` 格式化代码
- 函数注释使用标准 godoc 格式
- 错误处理不能忽略
- 变量命名使用驼峰命名法

### 测试要求

- 新功能必须包含测试用例
- Bug 修复需添加回归测试
- 保持测试覆盖率 > 80%

```bash
go test -cover
```

### 文档更新

如果修改了以下内容，请同步更新文档：

- API 端点
- 环境变量
- 配置选项
- 部署步骤

需要更新的文件：
- `README.md`
- `README.zh.md`

## 项目优先级

当前欢迎以下贡献：

### 高优先级
- [ ] 支持 Redis 作为缓存后端
- [ ] 上游服务器健康检查
- [ ] Prometheus 指标导出
- [ ] 基于 IP 的速率限制

### 中优先级
- [ ] 支持自定义上游配置文件
- [ ] 地理位置智能选择上游
- [ ] DNS 查询日志记录
- [ ] Docker Compose 示例

### 低优先级
- [ ] Web 管理界面
- [ ] DNS 查询统计面板
- [ ] 多架构 Docker 镜像

## 行为准则

- 尊重所有贡献者
- 欢迎建设性的讨论
- 拒绝任何形式的骚扰或歧视

## 问题？

如有疑问，可以：
- 在 Issue 中提问
- 查看现有的 Pull Request
- 查阅 [Go 官方文档](https://go.dev/doc/)

再次感谢你的贡献！🎉
