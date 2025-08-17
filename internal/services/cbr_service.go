package services

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/beevik/etree"
)

const (
	cbrEndpoint = "https://www.cbr.ru/DailyInfoWebServ/DailyInfo.asmx"
	soapAction  = "http://web.cbr.ru/KeyRate"
	dateLayout  = "2006-01-02"
)

type CBRService struct {
	client *http.Client
	margin float64
}

func NewCBRService(margin float64) *CBRService {
	return &CBRService{
		client: &http.Client{Timeout: 10 * time.Second},
		margin: margin,
	}
}

func (s *CBRService) buildSOAPRequest() string {
	from := time.Now().AddDate(0, 0, -1).Format(dateLayout)
	to := time.Now().Format(dateLayout)
	return fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
<soap12:Envelope xmlns:soap12="http://www.w3.org/2003/05/soap-envelope">
  <soap12:Body>
    <KeyRate xmlns="http://web.cbr.ru/">
      <fromDate>%s</fromDate>
      <ToDate>%s</ToDate>
    </KeyRate>
  </soap12:Body>
</soap12:Envelope>`, from, to)
}

func (s *CBRService) GetKeyRate() (float64, error) {
	reqBody := s.buildSOAPRequest()
	req, err := http.NewRequest("POST", cbrEndpoint, bytes.NewBufferString(reqBody))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/soap+xml; charset=utf-8")
	req.Header.Set("SOAPAction", soapAction)

	resp, err := s.client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, err
	}

	doc := etree.NewDocument()
	if err := doc.ReadFromBytes(raw); err != nil {
		return 0, err
	}
	el := doc.FindElement("//diffgram/KeyRate/KR/Rate")
	if el == nil {
		return 0, fmt.Errorf("rate not found")
	}
	var rate float64
	if _, err := fmt.Sscanf(el.Text(), "%f", &rate); err != nil {
		return 0, err
	}
	return rate + s.margin, nil
}
