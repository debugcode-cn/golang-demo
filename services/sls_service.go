package services

import (
	"fmt"
	"log"
	"sync"
	"time"

	"golang-demo/config"

	"github.com/aliyun/aliyun-log-go-sdk/producer"
)

// SLSService SLS日志服务
type SLSService struct {
	producer  *producer.Producer
	slsConfig *config.SLSConfig
	logChan   chan map[string]string
	wg        sync.WaitGroup
	stopChan  chan struct{}
}

// NewSLSService 创建SLS服务实例
func NewSLSService(cfg *config.SLSConfig) (*SLSService, error) {
	// 检查是否启用
	if !cfg.Enabled {
		return nil, fmt.Errorf("SLS未启用")
	}

	// 检查必要的配置
	if cfg.Endpoint == "" || cfg.AccessKeyID == "" || cfg.AccessKeySecret == "" || cfg.ProjectName == "" {
		return nil, fmt.Errorf("SLS配置不完整，请检查配置文件中的sls配置项")
	}

	// 创建Producer配置
	producerConfig := producer.GetDefaultProducerConfig()
	producerConfig.Endpoint = cfg.Endpoint
	producerConfig.AccessKeyID = cfg.AccessKeyID
	producerConfig.AccessKeySecret = cfg.AccessKeySecret

	// 初始化Producer
	prod := producer.InitProducer(producerConfig)
	prod.Start()

	// 创建带缓冲的channel，缓冲1000条日志，避免阻塞
	logChan := make(chan map[string]string, 1000)
	stopChan := make(chan struct{})

	service := &SLSService{
		producer:  prod,
		slsConfig: cfg,
		logChan:   logChan,
		stopChan:  stopChan,
	}

	// 启动后台worker处理日志
	service.startWorker()

	return service, nil
}

// SendLog 发送日志到SLS（非阻塞，立即返回）
// 使用channel缓冲，完全解耦，不影响API响应时间
func (s *SLSService) SendLog(contents map[string]string) error {
	if s.producer == nil {
		return fmt.Errorf("SLS producer未初始化")
	}

	// 非阻塞发送到channel，如果channel满了则丢弃日志（避免阻塞）
	select {
	case s.logChan <- contents:
		// 成功放入channel
		return nil
	default:
		// channel满了，丢弃日志（避免阻塞请求）
		// 在生产环境中，可以考虑记录到本地日志或告警
		return fmt.Errorf("日志队列已满，丢弃日志")
	}
}

// startWorker 启动后台worker处理日志
func (s *SLSService) startWorker() {
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		for {
			select {
			case logData := <-s.logChan:
				// 处理日志
				s.sendLogToSLS(logData)
			case <-s.stopChan:
				// 收到停止信号，处理完剩余日志后退出
				for {
					select {
					case logData := <-s.logChan:
						s.sendLogToSLS(logData)
					default:
						return
					}
				}
			}
		}
	}()
}

// sendLogToSLS 实际发送日志到SLS
func (s *SLSService) sendLogToSLS(contents map[string]string) {
	// 使用GenerateLog创建日志，它接受logTime和map[string]string
	logTime := uint32(time.Now().Unix())
	log := producer.GenerateLog(logTime, contents)

	// 发送日志（SLS Producer内部是异步的）
	if err := s.producer.SendLog(s.slsConfig.ProjectName, s.slsConfig.LogstoreName, s.slsConfig.Topic, s.slsConfig.Source, log); err != nil {
		// 如果SLS发送失败，记录到标准错误输出
		// 在生产环境中，可以考虑重试或记录到本地日志
		fmt.Printf("SLS日志发送失败: %v\n", err)
	}
}

// Close 关闭SLS服务（默认使用快速关闭）
// 由于只上报请求信息，日志量小，使用快速关闭，不等待积压日志
// 注意：会丢弃channel中未处理的日志和Producer中未发送的日志
func (s *SLSService) Close() {
	s.CloseFast()
}

// CloseWithTimeout 关闭SLS服务，可指定超时时间
// timeoutMs: 关闭超时时间（毫秒）
// 说明：
// 1. 先停止接收新日志，处理完channel中的日志（通常很快，因为只上报请求信息）
// 2. 然后等待SLS Producer发送完已缓存的日志（最多等待timeoutMs毫秒）
// 3. 如果超时，会强制关闭，可能丢失部分未发送的日志
func (s *SLSService) CloseWithTimeout(timeoutMs int64) {
	log.Printf("正在关闭SLS服务，等待日志发送完成（最多等待%d秒）...", timeoutMs/1000)

	// 1. 停止接收新日志，关闭stopChan
	close(s.stopChan)

	// 2. 等待worker处理完channel中的日志
	// 由于只上报请求信息，日志量小，通常很快就能处理完
	s.wg.Wait()
	log.Println("后台worker已停止，channel中的日志已处理完成")

	// 3. 关闭Producer，等待SLS发送完已缓存的日志
	// 由于只上报请求信息，日志量小，通常很快就能发送完
	if s.producer != nil {
		if err := s.producer.Close(timeoutMs); err != nil {
			log.Printf("关闭SLS Producer时出错: %v", err)
		} else {
			log.Println("SLS服务已成功关闭")
		}
	}
}

// CloseFast 快速关闭SLS服务，不等待积压日志
// 适用于只上报请求信息的场景，日志量小，丢失少量日志可接受
// 注意：会丢弃channel中未处理的日志和Producer中未发送的日志
func (s *SLSService) CloseFast() {
	log.Println("快速关闭SLS服务，不等待积压日志（可能丢失少量日志）...")

	// 停止接收新日志
	close(s.stopChan)

	// 不等待worker处理完，直接关闭Producer
	// 由于只上报请求信息，日志量小，丢失少量日志可接受
	if s.producer != nil {
		s.producer.SafeClose() // 安全关闭，不等待，立即返回
	}

	log.Println("SLS服务已快速关闭")
}
