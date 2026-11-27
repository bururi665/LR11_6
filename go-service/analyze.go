package main

import "sort"

// Line — позиция заказа.
type Line struct {
	Name  string  `json:"name" binding:"required"`
	Price float64 `json:"price" binding:"gte=0"`
	Qty   int     `json:"qty" binding:"required,gt=0"`
}

type AnalyzeRequest struct {
	Customer string `json:"customer" binding:"required"`
	Lines    []Line `json:"lines" binding:"required,min=1,dive"`
}

type LineTotal struct {
	Name  string  `json:"name"`
	Total float64 `json:"total"`
}

type AnalyzeResponse struct {
	Customer  string      `json:"customer"`
	Total     float64     `json:"total"`
	ItemCount int         `json:"item_count"`
	Average   float64     `json:"average_line"`
	Top       []LineTotal `json:"top"`
}

// Analyze считает итоги и топ-3 позиции по сумме.
func Analyze(req AnalyzeRequest) AnalyzeResponse {
	resp := AnalyzeResponse{Customer: req.Customer}
	totals := make([]LineTotal, 0, len(req.Lines))
	for _, l := range req.Lines {
		sum := l.Price * float64(l.Qty)
		totals = append(totals, LineTotal{Name: l.Name, Total: sum})
		resp.Total += sum
		resp.ItemCount += l.Qty
	}
	resp.Average = resp.Total / float64(len(req.Lines))
	sort.Slice(totals, func(i, j int) bool { return totals[i].Total > totals[j].Total })
	if len(totals) > 3 {
		totals = totals[:3]
	}
	resp.Top = totals
	return resp
}
