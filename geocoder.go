package locationdetector

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// Default HTTP request timeout
const defaultRequestTimeout = 10 * time.Minute

// Geocoder interface
type Geocoder interface {
	Search(ctx context.Context, address string) (lat, lng float64, err error)
	Params(url.Values) Geocoder
	Method(string) Geocoder
	Body(io.Reader) Geocoder
	Headers(map[string]string) Geocoder
}

// Common Geocoder model
type geocoder struct {

	// API of geocoding service
	api string

	// Request method. Defaults is GET
	method string

	// Request params
	params url.Values

	// Request body
	body io.Reader

	// Request HTTP headers
	headers map[string]string

	// Function called before the request is executed
	requester Requester

	// Function called after the request is executed
	responder Responder
}

// Function for prepearing request
// in this function you can set request parameters such as method, body, parameters or headers.
type Requester func(g Geocoder, address string)

// Responder decode response body into lat and lng
type Responder func(body io.Reader) (lat, lng float64, err error)

// NewGeocoder creates new Geocoder
func NewGeocoder(api string, requester Requester, responder Responder) Geocoder {

	return &geocoder{
		api:       api,
		method:    http.MethodGet,
		params:    make(url.Values),
		body:      nil,
		headers:   make(map[string]string),
		requester: requester,
		responder: responder,
	}
}

// Params sets request params
func (g *geocoder) Params(params url.Values) Geocoder {
	g.params = params
	return g
}

// Method sets request method
func (g *geocoder) Method(method string) Geocoder {
	g.method = method
	return g
}

// Body sets request body
func (g *geocoder) Body(body io.Reader) Geocoder {
	g.body = body
	return g
}

// Headers sets request headers
func (g *geocoder) Headers(headers map[string]string) Geocoder {
	g.headers = headers
	return g
}

// Search try to find coordinates by address by using geocoding service
func (g *geocoder) Search(ctx context.Context, address string) (lat, lng float64, err error) {
	g.requester(g, address)

	url := g.api + "?" + g.params.Encode()

	request, err := http.NewRequestWithContext(ctx, g.method, url, g.body)

	if err != nil {
		err = fmt.Errorf("error build request: %s", err.Error())
		return
	}

	for k, v := range g.headers {
		request.Header.Set(k, v)
	}

	client := http.Client{
		Timeout: defaultRequestTimeout,
		Transport: &http.Transport{

			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true,
			},
		},
	}

	response, err := client.Do(request)

	if err != nil {
		err = fmt.Errorf(
			"error make request with status %d and reson %s: %s",
			response.StatusCode, response.Status, err.Error(),
		)

		return
	}

	defer response.Body.Close()

	return g.responder(response.Body)
}

// GeocoderOSM creates OSM Geocoder
func GeocoderOSM() Geocoder {
	const api = "https://nominatim.openstreetmap.org/search"

	var requester Requester = func(g Geocoder, address string) {
		params := url.Values{}
		params.Set("q", address)
		params.Set("format", "json")

		g.Params(params)
	}

	responder := Responder(func(body io.Reader) (lat float64, lng float64, err error) {
		var results []struct {
			Lat string `json:"lat"`
			Lon string `json:"lon"`
		}

		if err = json.NewDecoder(body).Decode(&results); err != nil {
			err = fmt.Errorf("error decode response: %s", err.Error())
			return
		}

		errs := make([]error, 0)

		for _, result := range results {
			if lat, err = strconv.ParseFloat(result.Lat, 64); err != nil {
				errs = append(errs, err)
				continue
			}

			if lng, err = strconv.ParseFloat(result.Lon, 64); err != nil {
				errs = append(errs, err)
				continue
			}

			return
		}

		err = errors.New("coordinates not found")

		if len(errs) > 0 {
			err = fmt.Errorf("%s: %s", err.Error(), errors.Join(errs...))
		}

		return
	})

	return NewGeocoder(api, requester, responder)
}
