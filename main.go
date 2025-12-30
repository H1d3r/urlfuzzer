package main

import (
	"bufio"
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
)

// 配置结构体
type Config struct {
	ConfusingChars map[string][]string `yaml:"confusing_chars"`
	ProtectedWords []string            `yaml:"protected_words"`
	Request        RequestConfig       `yaml:"request"`
	Output         OutputConfig        `yaml:"output"`
}

type RequestConfig struct {
	Timeout              int    `yaml:"timeout"`
	MaxConcurrent        int    `yaml:"max_concurrent"`
	Method               string `yaml:"method"`
	UserAgent            string `yaml:"user_agent"`
	InsecureSkipVerify   bool   `yaml:"insecure_skip_verify"`
	DelayBetweenRequests int    `yaml:"delay_between_requests"` // 请求之间延时（毫秒）
}

type OutputConfig struct {
	ShowResponseSize  bool   `yaml:"show_response_size"`
	ShowErrorDetails  bool   `yaml:"show_error_details"`
	OutputFile        string `yaml:"output_file"`         // 输出文件路径
	SeparateNormal    bool   `yaml:"separate_normal"`     // 是否将正常状态码单独分组
	NormalStatusCodes []int  `yaml:"normal_status_codes"` // 正常状态码列表
}

// Result 结构体用于存储结果信息
type Result struct {
	Index      int
	URL        string
	StatusCode int
}

// 从配置文件加载配置
func loadConfig(configFile string) (*Config, error) {
	data, err := os.ReadFile(configFile)
	if err != nil {
		return nil, err
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	return &config, nil
}

// 检查字符是否是可能混淆的字符
func isConfusingChar(c byte, confusingChars map[string][]string) bool {
	_, ok := confusingChars[string(c)]
	return ok
}

// 检查位置是否在保护单词内 - 优化版本
func isPositionInProtectedWord(url string, pos int, protectedWords []string) bool {
	// 创建一个映射来缓存保护单词的位置
	protectedPositions := make(map[int]bool)

	// 对每个保护单词，找到它在URL中的所有位置
	for _, word := range protectedWords {
		// 使用strings.Index进行优化的查找
		start := 0
		wordLower := strings.ToLower(word) // 转换为小写进行比较
		urlLower := strings.ToLower(url)   // 转换为小写进行比较

		for {
			index := strings.Index(urlLower[start:], wordLower)
			if index == -1 {
				break
			}
			actualIndex := start + index
			// 标记保护单词范围内的所有位置
			for i := actualIndex; i < actualIndex+len(word); i++ {
				protectedPositions[i] = true
			}
			start = actualIndex + 1
		}
	}

	// 检查给定位置是否在保护范围内
	return protectedPositions[pos]
}

// 生成所有可能的URL组合 - 优化版本
func generateURLs(originalURL string, confusingChars map[string][]string, protectedWords []string) []string {
	fmt.Printf("开始处理URL: %s\n", originalURL)

	// 预计算保护位置
	protectedPositions := make(map[int]bool)
	for _, word := range protectedWords {
		// 使用strings.Index进行优化的查找
		start := 0
		wordLower := strings.ToLower(word)       // 转换为小写进行比较
		urlLower := strings.ToLower(originalURL) // 转换为小写进行比较

		for {
			index := strings.Index(urlLower[start:], wordLower)
			if index == -1 {
				break
			}
			actualIndex := start + index
			// 标记保护单词范围内的所有位置
			for i := actualIndex; i < actualIndex+len(word); i++ {
				protectedPositions[i] = true
			}
			start = actualIndex + 1
		}
	}

	urlBytes := []byte(originalURL)
	var positions []int

	// 找出所有可能混淆的字符位置，排除保护单词内的字符
	for i, c := range urlBytes {
		if isConfusingChar(c, confusingChars) && !protectedPositions[i] {
			positions = append(positions, i)
		}
	}

	fmt.Printf("找到 %d 个可混淆的字符位置\n", len(positions))

	// 如果没有可能混淆的字符，返回原始URL
	if len(positions) == 0 {
		fmt.Println("没有可混淆的字符，返回原始URL")
		return []string{originalURL}
	}

	// 检查组合数量，如果过多则限制
	maxCombinations := 1
	for _, pos := range positions {
		originalChar := string(urlBytes[pos])
		alternatives := confusingChars[originalChar]
		maxCombinations *= len(alternatives)
	}

	fmt.Printf("可能的组合数量: %d\n", maxCombinations)

	// 如果组合数量超过阈值，只生成部分组合
	// if maxCombinations > 1000 {
	// 	fmt.Printf("警告: 可能的组合数量过多 (%d)，将限制生成的组合数量\n", maxCombinations)
	// 	return generateLimitedURLs(originalURL, confusingChars, positions, 1000)
	// }

	// 使用递归生成所有组合
	var result []string
	var generateCombinations func(int, []byte)
	generateCombinations = func(posIndex int, current []byte) {
		if posIndex >= len(positions) {
			// 创建URL副本
			urlCopy := make([]byte, len(current))
			copy(urlCopy, current)
			result = append(result, string(urlCopy))
			return
		}

		pos := positions[posIndex]
		originalChar := string(urlBytes[pos])
		alternatives := confusingChars[originalChar]

		for _, alt := range alternatives {
			current[pos] = alt[0]
			generateCombinations(posIndex+1, current)
		}
	}

	// 初始化当前URL副本
	startURL := make([]byte, len(urlBytes))
	copy(startURL, urlBytes)
	generateCombinations(0, startURL)

	fmt.Printf("生成了 %d 个URL组合\n", len(result))
	return result
}

// 生成有限数量的URL组合
func generateLimitedURLs(originalURL string, confusingChars map[string][]string, positions []int, maxCount int) []string {
	if len(positions) == 0 {
		return []string{originalURL}
	}

	urlBytes := []byte(originalURL)
	var result []string

	// 声明递归函数
	var generateCombinations func(int, []byte, int) int

	// 定义递归函数
	generateCombinations = func(posIndex int, current []byte, count int) int {
		if posIndex >= len(positions) {
			if len(result) < maxCount {
				// 创建URL副本
				urlCopy := make([]byte, len(current))
				copy(urlCopy, current)
				result = append(result, string(urlCopy))
			}
			return count + 1
		}

		if count >= maxCount {
			return count
		}

		pos := positions[posIndex]
		originalChar := string(urlBytes[pos])
		alternatives := confusingChars[originalChar]

		for _, alt := range alternatives {
			if count >= maxCount {
				break
			}
			current[pos] = alt[0]
			count = generateCombinations(posIndex+1, current, count)
		}

		return count
	}

	// 初始化当前URL副本
	startURL := make([]byte, len(urlBytes))
	copy(startURL, urlBytes)
	generateCombinations(0, startURL, 0)

	return result
}

// 从响应体中提取错误信息
func extractErrorInfo(body []byte) string {
	// 查找<Code>和</Code>之间的内容
	re := regexp.MustCompile(`<Code>(.*?)</Code>`)
	matches := re.FindStringSubmatch(string(body))
	if len(matches) > 1 {
		return matches[1]
	}

	// 查找<Message>和</Message>之间的内容
	re = regexp.MustCompile(`<Message>(.*?)</Message>`)
	matches = re.FindStringSubmatch(string(body))
	if len(matches) > 1 {
		return matches[1]
	}

	return "No error code found in response"
}

// 根据状态码返回颜色代码
func getColorCode(statusCode int) string {
	switch {
	case statusCode >= 200 && statusCode < 300:
		return "\033[32m" // 绿色
	case statusCode == 302:
		return "\033[36m" // 青色
	case statusCode >= 400 && statusCode < 500:
		return "\033[33m" // 黄色
	case statusCode >= 500:
		return "\033[31m" // 红色
	default:
		return "\033[37m" // 白色
	}
}

// 重置颜色
const resetColor = "\033[0m"

func main() {
	// 读取配置文件
	configFile := "config.yaml"
	config, err := loadConfig(configFile)
	if err != nil {
		fmt.Printf("读取配置文件错误: %v\n", err)
		return
	}

	// 读取URL文件
	urlFile := "url.txt"
	urlsFromFile, err := readLines(urlFile)
	if err != nil {
		fmt.Printf("读取URL文件错误: %v\n", err)
		return
	}

	// 过滤空行并去除空白字符
	var urls []string
	for _, line := range urlsFromFile {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			urls = append(urls, trimmed)
		}
	}

	if len(urls) == 0 {
		fmt.Println("url.txt 文件中没有有效的URL")
		return
	}

	fmt.Printf("从 url.txt 读取到 %d 个URL\n\n", len(urls))

	// 为每个URL生成混淆组合
	allGeneratedURLs := make([]string, 0)
	for i, originalURL := range urls {
		fmt.Printf("处理第 %d 个URL: %s\n", i+1, originalURL)

		// 生成所有可能的URL组合
		generatedURLs := generateURLs(originalURL, config.ConfusingChars, config.ProtectedWords)
		fmt.Printf("生成了 %d 个可能的URL组合\n", len(generatedURLs))

		allGeneratedURLs = append(allGeneratedURLs, generatedURLs...)

		// 如果URL数量太多，只显示前10个
		if len(generatedURLs) > 10 {
			fmt.Println("前10个URL示例:")
			for j := 0; j < 10; j++ {
				fmt.Printf("%d: %s\n", j+1, generatedURLs[j])
			}
			fmt.Println("...")
		} else {
			fmt.Println("所有URL:")
			for j, url := range generatedURLs {
				fmt.Printf("%d: %s\n", j+1, url)
			}
		}
		fmt.Println()
	}

	fmt.Printf("总共生成了 %d 个URL需要检查\n\n", len(allGeneratedURLs))

	// 使用并行处理检查URL状态码，限制并发数
	fmt.Printf("开始并行检查URL状态码 (共 %d 个URL)...\n", len(allGeneratedURLs))

	// 创建带缓冲的通道来限制并发数量
	maxConcurrent := config.Request.MaxConcurrent
	if maxConcurrent == 0 {
		maxConcurrent = 10 // 默认值
	}
	semaphore := make(chan struct{}, maxConcurrent)

	var wg sync.WaitGroup
	results := make(chan string, len(allGeneratedURLs))

	// 创建HTTP客户端，根据配置设置
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: config.Request.InsecureSkipVerify},
	}
	client := &http.Client{
		Transport: transport,
		Timeout:   time.Duration(config.Request.Timeout) * time.Second,
	}

	// 用于跟踪完成的URL数量
	var completedCount int64
	var mu sync.Mutex

	// 启动goroutine检查每个URL
	for i, url := range allGeneratedURLs {
		wg.Add(1)
		go func(u string, index int) {
			defer wg.Done()
			semaphore <- struct{}{}        // 获取信号量
			defer func() { <-semaphore }() // 释放信号量

			req, err := http.NewRequest(config.Request.Method, u, nil)
			if err != nil {
				results <- fmt.Sprintf("[%d/%d] URL: %s, 错误: %v", index+1, len(allGeneratedURLs), u, err)
				return
			}

			// 设置User-Agent，模拟浏览器请求
			req.Header.Set("User-Agent", config.Request.UserAgent)

			resp, err := client.Do(req)
			if err != nil {
				results <- fmt.Sprintf("[%d/%d] URL: %s, 错误: %v", index+1, len(allGeneratedURLs), u, err)
				return
			}
			defer resp.Body.Close()

			// 读取响应体，但限制大小以避免超时问题
			var body []byte
			var readErr error
			if config.Output.ShowResponseSize || config.Output.ShowErrorDetails {
				// 限制响应体大小以避免读取超时
				limitReader := io.LimitReader(resp.Body, 1024*1024) // 限制为1MB
				body, readErr = io.ReadAll(limitReader)
			}

			// 根据配置决定返回的内容
			var result string
			if readErr != nil {
				// 读取响应体失败，但仍显示状态码
				colorCode := getColorCode(resp.StatusCode)
				result = fmt.Sprintf("[%d/%d] URL: %s, 状态码: %s%d%s (响应体读取失败: %v)",
					index+1, len(allGeneratedURLs), u, colorCode, resp.StatusCode, resetColor, readErr)
			} else if config.Output.ShowResponseSize {
				colorCode := getColorCode(resp.StatusCode)
				result = fmt.Sprintf("[%d/%d] URL: %s, 状态码: %s%d%s, 响应大小: %d 字节",
					index+1, len(allGeneratedURLs), u, colorCode, resp.StatusCode, resetColor, len(body))
			} else if config.Output.ShowErrorDetails && resp.StatusCode == 403 {
				errorInfo := extractErrorInfo(body)
				colorCode := getColorCode(resp.StatusCode)
				result = fmt.Sprintf("[%d/%d] URL: %s, 状态码: %s%d%s, 错误代码: %s",
					index+1, len(allGeneratedURLs), u, colorCode, resp.StatusCode, resetColor, errorInfo)
			} else {
				colorCode := getColorCode(resp.StatusCode)
				result = fmt.Sprintf("[%d/%d] URL: %s, 状态码: %s%d%s",
					index+1, len(allGeneratedURLs), u, colorCode, resp.StatusCode, resetColor)
			}

			// 添加延时功能
			if config.Request.DelayBetweenRequests > 0 {
				time.Sleep(time.Duration(config.Request.DelayBetweenRequests) * time.Millisecond)
			}

			// 更新完成计数
			mu.Lock()
			completedCount++
			progress := fmt.Sprintf("进度: %d/%d (%.2f%%)", completedCount, int64(len(allGeneratedURLs)), float64(completedCount)/float64(len(allGeneratedURLs))*100)
			fmt.Printf("\r%s", strings.Repeat(" ", 50)) // 清除之前的进度显示
			fmt.Printf("\r%s", progress)                // 显示新进度
			mu.Unlock()

			results <- result
		}(url, i)
	}

	// 等待所有goroutine完成
	go func() {
		wg.Wait()
		close(results)
	}()

	// 准备结果存储
	var allResults []string
	var normalResults []string
	var errorResults []string

	// 收集结果并根据配置分组
	for result := range results {
		allResults = append(allResults, result)

		// 尝试从结果中提取状态码
		var isNormal bool
		for _, code := range config.Output.NormalStatusCodes {
			if strings.Contains(result, fmt.Sprintf("状态码: %d", code)) || containsStatusCodeWithColor(result, code) {
				isNormal = true
				break
			}
		}

		// 如果没有在配置的正常状态码中，检查是否为200或302
		if !isNormal && (containsStatusCodeWithColor(result, 200) || containsStatusCodeWithColor(result, 302)) {
			isNormal = true
		}

		if config.Output.SeparateNormal && isNormal {
			normalResults = append(normalResults, result)
		} else if config.Output.SeparateNormal {
			errorResults = append(errorResults, result)
		}
	}

	// 输出结果
	fmt.Println() // 换行以避免覆盖进度条

	if config.Output.SeparateNormal {
		// 首先输出正常状态码的结果
		if len(normalResults) > 0 {
			fmt.Println("\n=== 正常状态码结果 ===")
			for _, result := range normalResults {
				fmt.Println(result)
			}
		}

		// 然后输出错误状态码的结果
		if len(errorResults) > 0 {
			fmt.Println("\n=== 错误状态码结果 ===")
			for _, result := range errorResults {
				fmt.Println(result)
			}
		}

		// fmt.Printf("\n正常状态码: %v\n", config.Output.NormalStatusCodes)
		// fmt.Printf("正常状态码结果数量: %d\n", len(normalResults))
		// fmt.Printf("错误状态码结果数量: %d\n", len(errorResults))
	} else {
		// 按原始顺序输出所有结果
		for _, result := range allResults {
			fmt.Println(result)
		}
	}

	// 如果配置了输出文件，将结果写入文件
	if config.Output.OutputFile != "" {
		// 解析结果字符串，提取URL和状态码，创建Result对象
		var normalResultsParsed []Result
		var errorResultsParsed []Result

		for _, resultStr := range allResults {
			// 解析结果字符串以提取URL和状态码
			url, statusCode := parseResultString(resultStr)

			resultObj := Result{
				URL:        url,
				StatusCode: statusCode,
			}

			// 判断是否为正常状态码
			isNormal := false
			for _, code := range config.Output.NormalStatusCodes {
				if statusCode == code {
					isNormal = true
					break
				}
			}

			// 如果没有在配置的正常状态码中，检查是否为200或302
			if !isNormal && (statusCode == 200 || statusCode == 302) {
				isNormal = true
			}

			if config.Output.SeparateNormal && isNormal {
				normalResultsParsed = append(normalResultsParsed, resultObj)
			} else if config.Output.SeparateNormal {
				errorResultsParsed = append(errorResultsParsed, resultObj)
			}
		}

		// 设置索引
		for i := range normalResultsParsed {
			normalResultsParsed[i].Index = i + 1
		}
		for i := range errorResultsParsed {
			errorResultsParsed[i].Index = i + 1
		}

		err := writeResultsToFile(normalResultsParsed, errorResultsParsed, config.Output)
		if err != nil {
			fmt.Printf("写入输出文件错误: %v\n", err)
		} else {
			fmt.Printf("\n结果已保存到文件: %s\n", config.Output.OutputFile)
		}
	}
}

// 解析结果字符串，提取URL和状态码
func parseResultString(resultStr string) (string, int) {
	// 使用正则表达式提取URL和状态码
	// 匹配格式: [index/total] URL: <url>, 状态码: <status_code>
	// 需要考虑颜色代码的情况，如: 状态码: \x1b[32m200\x1b[0m
	// 匹配URL部分
	urlRegex := regexp.MustCompile(`URL: (.*?), 状态码:`)
	urlMatches := urlRegex.FindStringSubmatch(resultStr)

	if len(urlMatches) < 2 {
		return "", 0
	}

	url := urlMatches[1]

	// 匹配状态码部分，去除颜色代码
	statusCodeRegex := regexp.MustCompile(`状态码: (?:\x1b\[[0-9;]*m)?(\d+)(?:\x1b\[0m)?`)
	statusCodeMatches := statusCodeRegex.FindStringSubmatch(resultStr)

	if len(statusCodeMatches) < 2 {
		return url, 0
	}

	statusCode := 0
	fmt.Sscanf(statusCodeMatches[1], "%d", &statusCode)
	return url, statusCode
}

// 检查结果字符串中是否包含特定状态码（考虑颜色代码）
func containsStatusCodeWithColor(resultStr string, statusCode int) bool {
	// 创建包含颜色代码的正则表达式模式
	pattern := fmt.Sprintf(`状态码: (?:\\x1b\[[0-9;]*m)?%d(?:\\x1b\[0m)?`, statusCode)
	regex := regexp.MustCompile(pattern)
	return regex.MatchString(resultStr)
}

// 将结果写入文件
func writeResultsToFile(normalResults []Result, errorResults []Result, config OutputConfig) error {
	if config.OutputFile == "" {
		return nil
	}

	file, err := os.Create(config.OutputFile)
	if err != nil {
		return fmt.Errorf("创建输出文件失败: %w", err)
	}
	defer file.Close()

	// 写入报告头部
	_, err = file.WriteString("Fuzzer 结果报告\n")
	if err != nil {
		return err
	}

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	_, err = file.WriteString(fmt.Sprintf("生成时间: %s\n", timestamp))
	if err != nil {
		return err
	}

	totalCount := len(normalResults) + len(errorResults)
	_, err = file.WriteString(fmt.Sprintf("总共检查URL数量: %d\n", totalCount))
	if err != nil {
		return err
	}

	_, err = file.WriteString(fmt.Sprintf("配置的正常状态码: %v\n", config.NormalStatusCodes))
	if err != nil {
		return err
	}

	// 写入正常状态码结果
	_, err = file.WriteString("=== 正常状态码结果 ===\n")
	if err != nil {
		return err
	}

	if len(normalResults) > 0 {
		for _, result := range normalResults {
			_, err = file.WriteString(fmt.Sprintf("[%d/%d] URL: %s, 状态码: %d\n", result.Index, totalCount, result.URL, result.StatusCode))
			if err != nil {
				return err
			}
		}
	} else {
		_, err = file.WriteString("未找到正常状态码结果\n")
		if err != nil {
			return err
		}
	}

	// 写入错误状态码结果
	_, err = file.WriteString("=== 错误状态码结果 ===\n")
	if err != nil {
		return err
	}

	if len(errorResults) > 0 {
		for _, result := range errorResults {
			_, err = file.WriteString(fmt.Sprintf("[%d/%d] URL: %s, 状态码: %d\n", result.Index, totalCount, result.URL, result.StatusCode))
			if err != nil {
				return err
			}
		}
	} else {
		_, err = file.WriteString("未找到错误状态码结果\n")
		if err != nil {
			return err
		}
	}

	return nil
}

// 读取文件内容，支持多行
func readLines(filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	return lines, scanner.Err()
}
