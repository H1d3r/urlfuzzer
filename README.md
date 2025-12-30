# URL Fuzzer

URL Fuzzer 是一个用于检测URL混淆攻击的工具，通过替换URL中的相似字符来生成可能的混淆URL，并检查这些URL的响应状态码。

## 功能特点

- **字符混淆检测**：通过替换URL中的相似字符（如 `l` 和 `I`）生成可能的混淆URL
- **保护词机制**：可以设置保护词，避免在特定关键词中的字符被混淆
- **并发请求**：支持并发请求以提高检测效率
- **结果分组**：可以根据状态码将结果分为正常和错误两类
- **输出定制**：支持多种输出选项，包括响应大小和错误详情
- **结果保存**：可将检测结果保存到文件中

## 安装

1. 确保您已安装 Go 1.16 或更高版本
2. 克隆项目到本地：
   ```bash
   git clone <repository-url>
   cd urlfuzzer
   ```

## 配置

工具通过 `config.yaml` 文件进行配置，主要配置项包括：

### 混淆字符配置 (confusing_chars)
定义哪些字符可以被替换为其他字符，例如：
```yaml
confusing_chars:
  "l": ["l", "I"]
  "I": ["I", "l"]
```

### 保护词配置 (protected_words)
定义在哪些关键词中不应进行字符混淆，例如：
```yaml
protected_words:
  - "oss"
  - "qcloud"
  - "tencentcloud"
```

### 请求配置 (request)
- `timeout`: 请求超时时间（秒）
- `max_concurrent`: 最大并发请求数
- `method`: HTTP请求方法
- `user_agent`: 用户代理字符串
- `insecure_skip_verify`: 是否跳过SSL证书验证
- `delay_between_requests`: 请求间延时（毫秒）

### 输出配置 (output)
- `show_response_size`: 是否显示响应大小
- `show_error_details`: 是否显示错误详情
- `output_file`: 输出文件路径
- `separate_normal`: 是否将正常状态码结果单独分组
- `normal_status_codes`: 正常状态码列表

## 使用方法

1. 在 `url.txt` 文件中添加要检测的URL，每行一个URL
2. 根据需要修改 `config.yaml` 配置文件
3. 运行程序：
   ```bash
   make run
   ```
   或者直接运行：
   ```bash
   go run main.go
   ```

## 构建

使用 Makefile 构建：
```bash
make build
```

这将在 `bin/` 目录下生成可执行文件。

## 输出说明

- 正常状态码：绿色显示（200-299）
- 重定向状态码：青色显示（302）
- 客户端错误：黄色显示（400-499）
- 服务器错误：红色显示（500+）

## 示例

假设原始URL为 `https://example.com/login`，如果 `l` 字符被配置为可混淆字符，工具会生成类似 `https://exampIe.com/login` 的URL进行测试。

## 注意事项

- 请确保在合法授权范围内使用此工具
- 不要对生产环境进行大规模测试，以免影响正常服务
- 配置合理的并发数和延时，避免对目标服务器造成压力

