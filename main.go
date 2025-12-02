package main

import (
	"encoding/xml"
	"fmt"
	"io"
	"log"
	"net/http"
)

const Url string = "https://www.tcmb.gov.tr/kurlar/today.xml"

type Currency struct {
	XMLName      xml.Name `xml:"Currency"`
	CurrencyName string   `xml:"CurrencyName"`
	ForexSelling float64  `xml:"ForexSelling"`
}
type Tarih_Date struct {
	XMLName xml.Name   `xml:"Tarih_Date"`
	Rates   []Currency `xml:"Currency"`
}

func GetRate(name string) (rate float64) {
	resp, err := http.Get(Url)
	if err != nil {
		log.Fatal(err)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}
	var r Tarih_Date
	xml.Unmarshal(data, &r)

	getInfo := make(map[string]float64)

	for _, v := range r.Rates {
		getInfo[v.CurrencyName] = v.ForexSelling
	}
	rate = getInfo[name]
	return rate
}

func main() {
	//for usd rate please send "US DOLLAR"
	//for eur rate please send "EURO"
	//for gbp rate please send "POUND STERLING"

	usRate := GetRate("US DOLLAR")
	fmt.Printf("usd: %.5f\n", usRate)

	eurRate := GetRate("EURO")
	fmt.Printf("eur: %.5f\n", eurRate)

	gbpRate := GetRate("POUND STERLING")
	fmt.Printf("gbp: %.5f\n", gbpRate)

}

func init() {
	fmt.Println("Starting to get dates from : ", Url)
}
