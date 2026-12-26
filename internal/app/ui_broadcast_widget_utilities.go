package app

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
)

var broadcastClockIcon = strokeIcon("<circle cx='12' cy='12' r='8'/><path d='M12 7v5l3 2'/>")
var broadcastWeatherIcon = strokeIcon("<path d='M7 18h10a4 4 0 0 0 0-8h-.6a5.5 5.5 0 0 0-10.5 1.5A3.3 3.3 0 0 0 7 18z'/>")

type broadcastWeatherCity struct {
	Name    string  `json:"name"`
	Country string  `json:"country"`
	Region  string  `json:"admin1"`
	Lat     float64 `json:"latitude"`
	Lon     float64 `json:"longitude"`
}

func (city broadcastWeatherCity) valid() bool {
	n := strings.TrimSpace(city.Name)
	return n != "" && len(n) <= 160 && len(city.Country) <= 160 && len(city.Region) <= 160 &&
		city.Lat >= -90 && city.Lat <= 90 && city.Lon >= -180 && city.Lon <= 180
}

type broadcastWeatherState struct {
	query, notice                  string
	choices                        []broadcastWeatherCity
	stamp                          time.Time
	temp                           float64
	condition                      int
	hasTemp, searching, refreshing bool
	generation                     uint64
}

var broadcastWeatherClient = &http.Client{
	Timeout:       6 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func broadcastWeatherJSON(ctx context.Context, address string, q url.Values, dst any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address+"?"+q.Encode(), nil)
	if err != nil {
		return err
	}
	res, err := broadcastWeatherClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("weather HTTP %d", res.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(dst)
}

func broadcastFindWeatherCities(ctx context.Context, name, lang string) ([]broadcastWeatherCity, error) {
	var found struct {
		Results []broadcastWeatherCity `json:"results"`
	}
	q := url.Values{"name": {name}, "count": {"3"}, "language": {lang}, "format": {"json"}}
	err := broadcastWeatherJSON(ctx, "https://geocoding-api.open-meteo.com/v1/search", q, &found)
	if err != nil {
		return nil, err
	}
	hits := found.Results[:0]
	for _, city := range found.Results[:min(3, len(found.Results))] {
		if city.valid() {
			hits = append(hits, city)
		}
	}
	return hits, nil
}

func broadcastReadConditions(ctx context.Context, city broadcastWeatherCity) (float64, int, error) {
	var data struct {
		Current struct {
			Temp *float64 `json:"temperature_2m"`
			Code *int     `json:"weather_code"`
		} `json:"current"`
	}
	q := url.Values{
		"latitude": {strconv.FormatFloat(city.Lat, 'f', 4, 64)}, "longitude": {strconv.FormatFloat(city.Lon, 'f', 4, 64)},
		"current": {"temperature_2m,weather_code"}, "temperature_unit": {"celsius"}, "timezone": {"UTC"},
	}
	if err := broadcastWeatherJSON(ctx, "https://api.open-meteo.com/v1/forecast", q, &data); err != nil {
		return 0, -1, err
	}
	if data.Current.Temp == nil || *data.Current.Temp < -100 || *data.Current.Temp > 75 {
		return 0, -1, fmt.Errorf("temperature missing")
	}
	code := -1
	if data.Current.Code != nil {
		code = *data.Current.Code
	}
	return *data.Current.Temp, code, nil
}

func (a *app) broadcastWeatherSearch(v *homeLayoutPanel) {
	s := &v.weather
	q := strings.Join(strings.Fields(s.query), " ")
	if !previewUtilitiesEnabled() || len([]rune(q)) < 2 || len(q) > 160 || s.searching || s.refreshing || v.editing || v.preview || a.win == nil {
		return
	}
	s.searching, s.notice, s.choices = true, "", nil
	s.generation++
	account, gen, lang := v.account, s.generation, a.settings.Language
	go func() {
		hits, err := broadcastFindWeatherCities(context.Background(), q, lang)
		a.post(func() {
			v := a.homeLayoutState()
			s := &v.weather
			if v.account != account || s.generation != gen {
				return
			}
			s.searching = false
			if err != nil {
				s.notice = "Weather is unavailable"
			} else if len(hits) == 0 {
				s.notice = "No matching cities"
			} else {
				s.choices = hits
			}
		})
	}()
}

func (a *app) broadcastWeatherRefresh(v *homeLayoutPanel, city broadcastWeatherCity) {
	s := &v.weather
	if !previewUtilitiesEnabled() || !city.valid() || s.refreshing || v.editing || v.preview || a.win == nil {
		return
	}
	s.refreshing, s.notice = true, ""
	s.generation++
	account, gen := v.account, s.generation
	go func() {
		temp, condition, err := broadcastReadConditions(context.Background(), city)
		a.post(func() {
			v := a.homeLayoutState()
			s := &v.weather
			if v.account != account || s.generation != gen || v.saved.broadcast().City != city {
				return
			}
			s.refreshing = false
			if err != nil {
				s.notice = "Weather is unavailable"
				return
			}
			s.temp, s.condition, s.stamp, s.hasTemp = temp, condition, time.Now(), true
		})
	}()
}

func (a *app) broadcastUtilityWidget(c *ui.Context, w broadcastWidget, layout broadcastHomePrefs, width, height float32) {
	p := a.pal
	spec := w.spec()
	panel := ui.Column(c).Width(width).MinWidth(0).Shrink(1).Height(height).Clip().Padding(12).Gap(8)
	a.broadcastPanel(c, panel, p.sidebar, 15).Children(func() {
		ui.Row(c.Key("head")).FillWidth().AlignItems(ui.Center).Gap(7).Children(func() {
			identityIconAt(c.Key("mark"), spec.icon, 17).TextColor(p.accent).Shrink(0).AccessHidden(true)
			metadataText(c.Key("title"), l10n.T(spec.title)).Role(ui.RoleHeading).Level(3).TextColor(p.text).FontSize(14).FontWeight(700)
		})
		if w == broadcastWidgetQuickLook {
			a.broadcastQuickLook(c.Key("quick-look"), layout.City, width)
			return
		}
		if w == broadcastWidgetClock {
			now := c.Now().Local()
			if !a.homeLayout.preview {
				c.After(max(time.Millisecond, time.Minute-now.Sub(now.Truncate(time.Minute))))
			}
			ui.Column(c.Key("time-panel")).Grow(1).FillWidth().Center().Gap(8).Children(func() {
				digits := now.Format("15:04")
				size := min(56, max(28, width*.24))
				carbonDisplay(c, ui.Text(c.Key("digits"), digits).Direction(ui.LeftToRight).TextAlign(ui.Center).FontSize(size).TextColor(p.text), digits, size)
				ui.Text(c.Key("date"), now.Format("2006-01-02")).Direction(ui.LeftToRight).FontSize(13).TextColor(p.muted)
			})
			return
		}
		a.broadcastWeatherBody(c.Key("weather"), layout.City, false)
	})
}

func (a *app) broadcastWeatherBody(c *ui.Context, city broadcastWeatherCity, compact bool) {
	p, v := a.pal, &a.homeLayout
	s := &v.weather
	body := ui.Column(c).FillWidth().Grow(1).MinHeight(0).Gap(5)
	if compact && city.valid() && s.hasTemp && s.query == "" && s.notice == "" {
		body.Justify(ui.Center)
	}
	body.Children(func() {
		if city.valid() {
			metadataText(c.Key("city"), city.Name).FontWeight(700).SingleLine().MinWidth(0).TextColor(p.text)
			if s.hasTemp {
				value := fmt.Sprintf("%.0f°C", s.temp)
				if compact {
					condition, icon := broadcastWeatherLook(s.condition)
					ui.Row(c.Key("conditions")).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
						identityIconAt(c.Key("glyph"), icon, 40).TextColor(p.text).Shrink(0).AccessHidden(true)
						ui.Text(c.Key("temp"), value).Direction(ui.LeftToRight).FontSize(31).SingleLine().TextColor(p.text)
					})
					metadataText(c.Key("condition"), l10n.T(condition)).MinWidth(0).MaxLines(1).FontSize(13).TextColor(p.muted)
				} else {
					ui.Text(c.Key("temp"), value).Direction(ui.LeftToRight).FontSize(32).SingleLine().TextColor(p.text)
				}
				if !compact {
					ui.Text(c.Key("update-time"), s.stamp.Local().Format("15:04")).Direction(ui.LeftToRight).FontSize(12).TextColor(p.muted)
				}
			}
		}
		if a.homeLayout.preview {
			if !city.valid() {
				metadataText(c.Key("start"), l10n.T("Choose a city after saving")).FontSize(13).TextColor(p.muted)
			}
			return
		}
		if !city.valid() || s.query != "" || len(s.choices) > 0 {
			label := l10n.T("City")
			field := ui.TextInput(c.Key("city-search"), &s.query).Label(label).Placeholder(label).FillWidth().MaxLength(80)
			if motionButton(c.Key("find-city"), l10n.T("Find city")).FocusRing(true).Disabled(s.searching || s.refreshing).Clicked() || field.Submitted() {
				a.broadcastWeatherSearch(v)
			}
			for i, result := range s.choices {
				name := result.Name
				if result.Region != "" && result.Region != result.Name {
					name += ", " + result.Region
				}
				if result.Country != "" {
					name += ", " + result.Country
				}
				b := ui.ButtonBase(c.Key(i)).FillWidth().MinHeight(27).Padding(3, 6).Radius(5).FocusRing(true).Background(p.identity.raised).Label(name)
				b.Children(func() {
					metadataText(c.Key("result"), name).SingleLine().MinWidth(0).FontSize(12).TextColor(p.text).AccessHidden(true)
				})
				if b.Clicked() && !v.editing {
					next := v.saved.clone()
					board := next.broadcast()
					board.City = result
					next.Broadcast = &board
					if a.applyHomeLayout(v, next) {
						*s = broadcastWeatherState{generation: s.generation}
						a.broadcastWeatherRefresh(v, result)
					} else {
						s.notice = "Could not save your Home layout."
					}
					break
				}
			}
		} else {
			ui.Row(c.Key("actions")).Wrap().Gap(4).Children(func() {
				if motionButton(c.Key("refresh"), l10n.T("Refresh")).FocusRing(true).Disabled(s.refreshing).Clicked() {
					a.broadcastWeatherRefresh(v, city)
				}
				if motionButton(c.Key("change"), l10n.T("Change city")).FocusRing(true).Disabled(s.refreshing).Clicked() {
					s.query = city.Name
					s.hasTemp = false
				}
			})
		}
		if s.searching || s.refreshing {
			metadataText(c.Key("loading"), l10n.T("Loading…")).FontSize(12).TextColor(p.muted)
		}
		if s.notice != "" {
			metadataText(c.Key("status"), l10n.T(s.notice)).FontSize(12).TextColor(p.text).MaxLines(2)
		}
	})
	ui.Row(c.Key("source")).FillWidth().AlignItems(ui.Center).Gap(5).Children(func() {
		link := func(key, label, address string) {
			b := ui.ButtonBase(c.Key(key)).Label(label).MinHeight(26).Padding(3, 4).FocusRing(true).Radius(4)
			if b.Hovered() {
				b.Background(p.hover)
			}
			b.Children(func() {
				ui.Text(c.Key(key+"-label"), label).Direction(ui.LeftToRight).FontSize(11).TextColor(p.muted).SingleLine().AccessHidden(true)
			})
			if b.Clicked() && !v.preview {
				_ = mygo.Shell.OpenExternal(address)
			}
		}
		link("open-meteo", "Open-Meteo", "https://open-meteo.com/")
		link("license", "CC BY 4.0", "https://creativecommons.org/licenses/by/4.0/")
	})
}
