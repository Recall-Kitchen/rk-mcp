package rkmcp

import (
	"time"
)

// SearchResult is the JSON object returned by search tools.
type SearchResult struct {
	Recalls    []Recall `json:"recalls"`
	Hint       string   `json:"hint,omitempty"`
	Offset     int      `json:"offset"`
	NextOffset *int     `json:"nextOffset,omitempty"`
}

// Recalls is the historical wrapper; new responses also include offset fields.
type Recalls struct {
	Recalls []Recall `json:"recalls"`
}

type Recall struct {
	ID                string `json:"id"`
	RedirectedFrom    string `json:"redirectedFrom,omitempty"`
	Source            string `json:"source"`
	SourceCountry     string `json:"sourceCountry,omitempty"`
	SourceCountryName string `json:"sourceCountryName,omitempty"`

	Title                string `json:"title"`
	Description          string `json:"description"`
	DescriptionTruncated bool   `json:"descriptionTruncated,omitempty"`
	URL                  string `json:"url"`

	PublishedOn  time.Time  `json:"publishedOn"`
	Status       string     `json:"status,omitempty"`
	DisplayTitle string     `json:"displayTitle,omitempty"`
	Extracted    *Extracted `json:"extracted,omitempty"`
}

type Extracted struct {
	Locations         []string           `json:"locations,omitempty"`
	Establishments    []string           `json:"establishments,omitempty"`
	Stores            []string           `json:"stores,omitempty"`
	Products          []ExtractedProduct `json:"products,omitempty"`
	ProductsTruncated bool               `json:"productsTruncated,omitempty"`
	Images            []string           `json:"images,omitempty"`
	Contact           *ExtractedContact  `json:"contact,omitempty"`
}

type ExtractedProduct struct {
	Name         string   `json:"productName,omitempty"`
	Packaging    string   `json:"packaging,omitempty"`
	LotCodes     []string `json:"lotCodes,omitempty"`
	ModelNumbers []string `json:"modelNumbers,omitempty"`
	UPCs         []string `json:"upcs,omitempty"`
	UseByDates   []string `json:"useByDates,omitempty"`
}

type ExtractedContact struct {
	Phones   []string `json:"phones,omitempty"`
	Emails   []string `json:"emails,omitempty"`
	Websites []string `json:"websites,omitempty"`
}

// SearchOptions are optional filters for search_product_recalls.
type SearchOptions struct {
	Query  string
	Source string // one of the source values listed on Sources
	// Sources is an OR list of source filters: cpsc, fdafoodsafety, FDAMedWatch,
	// usda, nhtsa, canada, openfda, ukfsa, ukopss, aufsanz, auaccc, uscg,
	// eurapex, mxcofepris, mxprofeco, mxsenasica, fdawarns.
	Sources []string
	Since   string // YYYY-MM-DD
	Until   string // YYYY-MM-DD
	// Years is a rolling published window (1-50), ignored when Since is set.
	Years    int
	Location string
	Offset   int
	Limit    int
}

// IdentifierOptions are arguments for search_recalls_by_identifier.
type IdentifierOptions struct {
	UPC         string
	LotCode     string
	ModelNumber string
	ProductName string
	VIN         string
	Offset      int
	Limit       int
}

// VINLookupResult is the lookup_vin tool output. The full VIN is omitted.
type VINLookupResult struct {
	Decoder            string      `json:"decoder"`
	DecoderUnavailable bool        `json:"decoderUnavailable,omitempty"`
	Vehicle            VINVehicle  `json:"vehicle"`
	MatchSource        string      `json:"matchSource,omitempty"`
	Recalls            []VINRecall `json:"recalls"`
	VehicleHubURL      string      `json:"vehicleHubUrl,omitempty"`
	OpenRecallCheckURL string      `json:"openRecallCheckUrl"`
	Note               string      `json:"note"`
}

type VINVehicle struct {
	Make         string `json:"make,omitempty"`
	Model        string `json:"model,omitempty"`
	ModelYear    int    `json:"modelYear,omitempty"`
	Manufacturer string `json:"manufacturer,omitempty"`
	VehicleType  string `json:"vehicleType,omitempty"`
	BodyClass    string `json:"bodyClass,omitempty"`
	Trim         string `json:"trim,omitempty"`
}

type VINRecall struct {
	Campaign    string `json:"campaign,omitempty"`
	Title       string `json:"title"`
	Component   string `json:"component,omitempty"`
	PublishedOn string `json:"publishedOn,omitempty"`
	URL         string `json:"url"`
	RecallID    string `json:"recallId,omitempty"`
	NHTSAURL    string `json:"nhtsaUrl,omitempty"`
}
