package main

import (
	"encoding/json"
	"encoding/xml"
	"errors"
	"io"
	"os"
	"strings"
)

const maxTRXBytes = 32 * 1024 * 1024

type trxFailure struct {
	Name    string `json:"name"`
	Outcome string `json:"outcome"`
	Message string `json:"message,omitempty"`
}

type trxSummary struct {
	Total     int          `json:"total"`
	Passed    int          `json:"passed"`
	Failed    int          `json:"failed"`
	Other     int          `json:"other"`
	Failures  []trxFailure `json:"failures"`
	Truncated bool         `json:"truncated,omitempty"`
}

func boundedText(text string, limit int) string {
	text = strings.TrimSpace(text)
	if len(text) > limit {
		return strings.ToValidUTF8(text[:limit], "\uFFFD") + "…"
	}
	return text
}

func summarizeTRX(reader io.Reader) (trxSummary, error) {
	limited := &io.LimitedReader{R: reader, N: maxTRXBytes + 1}
	decoder := xml.NewDecoder(limited)
	summary := trxSummary{Failures: []trxFailure{}}
	depth := 0
	rootSeen := false
	rootClosed := false
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return trxSummary{}, err
		}
		switch element := token.(type) {
		case xml.StartElement:
			if depth == 0 {
				if rootSeen || element.Name.Local != "TestRun" {
					return trxSummary{}, errors.New("expected one TRX TestRun root")
				}
				rootSeen = true
			}
			if element.Name.Local != "UnitTestResult" {
				depth++
				continue
			}
			if depth == 0 {
				return trxSummary{}, errors.New("result outside TestRun")
			}
			var result struct {
				Name    string `xml:"testName,attr"`
				Outcome string `xml:"outcome,attr"`
				Message string `xml:"Output>ErrorInfo>Message"`
			}
			if err := decoder.DecodeElement(&result, &element); err != nil {
				return trxSummary{}, err
			}
			if !nonempty(result.Name) || !nonempty(result.Outcome) {
				return trxSummary{}, errors.New("TRX result missing name or outcome")
			}
			summary.Total++
			switch result.Outcome {
			case "Passed":
				summary.Passed++
			case "Failed", "Error", "Timeout", "Aborted":
				summary.Failed++
				if len(summary.Failures) < diagnosticLimit {
					summary.Failures = append(summary.Failures, trxFailure{boundedText(result.Name, 256), result.Outcome, boundedText(result.Message, diagnosticLineLimit)})
				} else {
					summary.Truncated = true
				}
			default:
				summary.Other++
			}
		case xml.EndElement:
			depth--
			if depth == 0 {
				rootClosed = true
			}
		}
	}
	if limited.N <= 0 || !rootSeen || !rootClosed || depth != 0 || summary.Total == 0 {
		return trxSummary{}, errors.New("oversize, incomplete or empty TRX")
	}
	return summary, nil
}

func trxCommand(args []string) error {
	if len(args) != 1 {
		return errors.New("usage: engineering trx RESULT.trx")
	}
	file, err := os.Open(args[0])
	if err != nil {
		return err
	}
	defer file.Close()
	summary, err := summarizeTRX(file)
	if err != nil {
		return err
	}
	if err := json.NewEncoder(os.Stdout).Encode(summary); err != nil {
		return err
	}
	if summary.Failed != 0 || summary.Other != 0 {
		return errors.New("TRX contains non-passing results")
	}
	return nil
}
