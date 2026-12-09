package model

import "time"

// Result - единица результата проверки одного URL
type Result struct {
	URL       string        `json:"url"`
	Status    int           `json:"status"`
	OK        bool          `json:"ok"`      // 2xx
	TTFB      time.Duration `json:"-"`       // Время до получения ответа от сервера (первого байта), Time To First Byte
	TTFBMs    int64         `json:"ttfb_ms"` // TTFB в миллисекундах
	SizeBytes int64         `json:"size_bytes"`
	Match     bool          `json:"match"`              // Найден ли в прочитанной части фрагмент 'contains'
	Location  string        `json:"location,omitempty"` // Заголовок Location для 3xx
	Error     string        `json:"Error,omitempty"`    // Строка ошибки, если есть
}

func (r *Result) Finalize() {
	r.TTFBMs = r.TTFB.Milliseconds()
}
