package evaluation

import (
	"bytes"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/twpayne/go-geom"
	"github.com/twpayne/go-gpx"
)

func TestParseClimatMeterData_Sample(t *testing.T) {
	input := "NanoClimameter MSa-LECEA v.20260506\n" +
		"aaaa-mm-dd hh:mm:ss;record;Latitude;Longitude;Altitude[m];Vitesse[km/h];Direction[deg];Temperature[C];Humidite[%];Pression[hPa];IR BOT[C];IR TOP[C];PM1[ug/m3];PM2.5[ug/m3];PM10[ug/m3];Bruit[dB];LuxHaut;LuxBas;DistGauche[cm];DistDroite[cm]\n" +
		"NanoClimameter MSa-LECEA v.20260506\n" +
		"aaaa-mm-dd hh:mm:ss;record;Latitude;Longitude;Altitude[m];Vitesse[km/h];Direction[deg];Temperature[C];Humidite[%];Pression[hPa];IR BOT[C];IR TOP[C];PM1[ug/m3];PM2.5[ug/m3];PM10[ug/m3];Bruit[dB];LuxHaut;LuxBas;DistGauche[cm];DistDroite[cm]\n" +
		"2026-08-18 11:20:09;0;46.20895;6.13674;483.3;0.1;0.0;30.5;36.2;924.8;31.2;15.4;7.0;7.4;7.4;51.0;32586.7;450.8;20.3;16.1;\n" +
		"2026-08-18 11:20:10;1;46.20895;6.13673;483.7;0.2;0.0;30.5;36.1;970.1;31.1;15.4;7.0;7.4;7.4;53.0;33073.3;456.7;20.3;16.1;\n" +
		"2026-08-18 11:20:11;2;46.20895;6.13673;484.2;0.2;0.0;30.4;36.2;970.1;31.2;15.4;7.0;7.4;7.4;57.0;34529.2;472.5;20.2;16.1;\n"

	data, err := parseClimatMeterData(strings.NewReader(input))
	if err != nil {
		t.Fatalf("parseClimatMeterData() error = %v", err)
	}
	if len(data) != 1 {
		t.Fatalf("len(data) = %d, want 1 trace", len(data))
	}
	if len(data[0]) != 3 {
		t.Fatalf("len(data[0]) = %d, want 3 points", len(data[0]))
	}

	p := data[0][0]
	if p.Sequence != 0 {
		t.Errorf("Sequence = %d, want 0", p.Sequence)
	}
	if p.Altitude != 483.3 {
		t.Errorf("Altitude = %v, want 483.3", p.Altitude)
	}
	if p.DistanceLeft != 0.203 || p.DistanceRight != 0.161 {
		t.Errorf("distances = (%v, %v), want (0.203, 0.161)", p.DistanceLeft, p.DistanceRight)
	}
	if p.Location == nil {
		t.Fatal("Location is nil")
	}
	if got := p.Location.SRID(); got != 4326 {
		t.Errorf("SRID = %d, want 4326", got)
	}
	coords := p.Location.Coords()
	if coords[0] != 6.13674 || coords[1] != 46.20895 {
		t.Errorf("coords = %v, want [6.13674 46.20895]", coords)
	}
	if got := p.Time.Format("2006-01-02 15:04:05"); got != "2026-08-18 11:20:09" {
		t.Errorf("Time = %s, want 2026-08-18 11:20:09", got)
	}
}

func TestParseClimatMeterData_Errors(t *testing.T) {
	header := "NanoClimameter MSa-LECEA v.20260506\n" +
		"aaaa-mm-dd hh:mm:ss;record;Latitude;Longitude;Altitude[m];Vitesse[km/h];Direction[deg];Temperature[C];Humidite[%];Pression[hPa];IR BOT[C];IR TOP[C];PM1[ug/m3];PM2.5[ug/m3];PM10[ug/m3];Bruit[dB];LuxHaut;LuxBas;DistGauche[cm];DistDroite[cm]\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "empty", input: "", want: "no climatmeter data found"},
		{name: "wrong device header", input: "wrong\n", want: "expected device header"},
		{name: "wrong columns header", input: "NanoClimameter MSa-LECEA v.20260506\nwrong\n", want: "expected columns header"},
		{name: "bad column count", input: header + "2026-08-18 11:20:09;0;1\n", want: "expected 20 columns"},
		{name: "bad number", input: header + "2026-08-18 11:20:09;0;nope;6.13674;483.3;0.1;0.0;30.5;36.2;924.8;31.2;15.4;7.0;7.4;7.4;51.0;32586.7;450.8;20.3;16.1\n", want: "parse latitude"},
		{name: "truncated after header", input: "NanoClimameter MSa-LECEA v.20260506\n", want: "unexpected end of file"},
		{name: "truncated no points", input: header, want: "no data points"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseClimatMeterData(strings.NewReader(tt.input))
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tt.want)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %q, want it to contain %q", err.Error(), tt.want)
			}
		})
	}
}

func TestClimatMeterData_ToGPX(t *testing.T) {
	firstTime := time.Date(2026, 8, 18, 11, 20, 9, 0, time.FixedZone("CEST", 2*60*60))
	secondTime := firstTime.Add(time.Second)
	data := climatMeterData{
		{
			{
				Location: geom.NewPointFlat(geom.XY, []float64{6.13674, 46.20895}),
				Altitude: 483.3,
				Time:     firstTime,
			},
			{
				Location: geom.NewPointFlat(geom.XY, []float64{6.13673, 46.20895}),
				Altitude: 483.7,
				Time:     secondTime,
			},
		},
		{
			{
				Location: geom.NewPointFlat(geom.XY, []float64{0, 0}),
				Time:     secondTime,
			},
		},
	}

	got := data.ToGPX()
	if len(got) != len(data) {
		t.Fatalf("len(GPX) = %d, want %d traces", len(got), len(data))
	}
	if got[0].Version != "1.1" {
		t.Errorf("Version = %q, want 1.1", got[0].Version)
	}
	if len(got[0].Trk) != 1 {
		t.Fatalf("len(first GPX Trk) = %d, want 1", len(got[0].Trk))
	}
	if len(got[0].Trk[0].TrkSeg) != 1 {
		t.Fatalf("len(first GPX segments) = %d, want 1", len(got[0].Trk[0].TrkSeg))
	}
	if len(got[0].Trk[0].TrkSeg[0].TrkPt) != 2 {
		t.Fatalf("len(first trace points) = %d, want 2", len(got[0].Trk[0].TrkSeg[0].TrkPt))
	}

	firstPoint := got[0].Trk[0].TrkSeg[0].TrkPt[0]
	if firstPoint.Lat != 46.20895 || firstPoint.Lon != 6.13674 {
		t.Errorf("first point coordinates = (%v, %v), want (46.20895, 6.13674)", firstPoint.Lat, firstPoint.Lon)
	}
	if firstPoint.Ele != 483.3 {
		t.Errorf("first point elevation = %v, want 483.3", firstPoint.Ele)
	}
	if !firstPoint.Time.Equal(firstTime) {
		t.Errorf("first point time = %v, want %v", firstPoint.Time, firstTime)
	}
	secondPoint := got[0].Trk[0].TrkSeg[0].TrkPt[1]
	if secondPoint.Lon != 6.13673 {
		t.Errorf("second point longitude = %v, want 6.13673", secondPoint.Lon)
	}
	zeroPoint := got[1].Trk[0].TrkSeg[0].TrkPt[0]
	if zeroPoint.Lat != 0 || zeroPoint.Lon != 0 {
		t.Errorf("zero point coordinates = (%v, %v), want (0, 0)", zeroPoint.Lat, zeroPoint.Lon)
	}

	var serialized bytes.Buffer
	if err := got[0].WriteIndent(&serialized, "", "  "); err != nil {
		t.Fatalf("WriteIndent() error = %v", err)
	}
	roundTrip, err := gpx.Read(&serialized)
	if err != nil {
		t.Fatalf("gpx.Read() error = %v", err)
	}
	if len(roundTrip.Trk) != 1 {
		t.Fatalf("round-trip track count = %d, want 1", len(roundTrip.Trk))
	}
	if len(roundTrip.Trk[0].TrkSeg) != 1 {
		t.Fatalf("round-trip segment count = %d, want 1", len(roundTrip.Trk[0].TrkSeg))
	}
	if len(roundTrip.Trk[0].TrkSeg[0].TrkPt) != 2 {
		t.Fatalf("round-trip first segment point count = %d, want 2", len(roundTrip.Trk[0].TrkSeg[0].TrkPt))
	}
	gotFirstPoint := roundTrip.Trk[0].TrkSeg[0].TrkPt[0]
	if gotFirstPoint.Lat != 46.20895 || gotFirstPoint.Lon != 6.13674 || gotFirstPoint.Ele != 483.3 {
		t.Errorf("round-trip first point = (%v, %v, %v), want (46.20895, 6.13674, 483.3)", gotFirstPoint.Lat, gotFirstPoint.Lon, gotFirstPoint.Ele)
	}
	if !gotFirstPoint.Time.Equal(firstTime) {
		t.Errorf("round-trip first point time = %v, want %v", gotFirstPoint.Time, firstTime)
	}
}

func TestClimatMeterData_ToGPX_Empty(t *testing.T) {
	for _, data := range []climatMeterData{{}, {nil}} {
		got := data.ToGPX()
		if len(got) != len(data) {
			t.Fatalf("len(GPX) = %d, want %d", len(got), len(data))
		}
		if len(data) > 0 && len(got[0].Trk[0].TrkSeg[0].TrkPt) != 0 {
			t.Errorf("len(empty trace points) = %d, want 0", len(got[0].Trk[0].TrkSeg[0].TrkPt))
		}
	}
}

func TestClimatMeterData_SetCrsToIsAtomicAndAcceptsEmptyData(t *testing.T) {
	if err := (climatMeterData{}).SetCrsTo(2056); err != nil {
		t.Errorf("SetCrsTo() on empty data error = %v, want nil", err)
	}

	first := geom.NewPoint(geom.XY).SetSRID(4326).MustSetCoords(geom.Coord{7.4386325, 46.9510828})
	second := geom.NewPoint(geom.XY).SetSRID(3857).MustSetCoords(geom.Coord{828381, 593273})
	firstBefore := append(geom.Coord(nil), first.Coords()...)
	data := climatMeterData{{
		{Location: first},
		{Location: second},
	}}

	if err := data.SetCrsTo(2056); err == nil {
		t.Fatal("SetCrsTo() error = nil, want an error for mixed source SRIDs")
	}
	if first.SRID() != 4326 || first.Coords()[0] != firstBefore[0] || first.Coords()[1] != firstBefore[1] {
		t.Errorf("first point changed after failed dataset conversion: SRID=%d, coords=%v", first.SRID(), first.Coords())
	}
}

func TestClimatMeterData_SetCrsToRoundTrip(t *testing.T) {
	const (
		longitude = 6.13674
		latitude  = 46.20895
	)
	point := geom.NewPoint(geom.XY).SetSRID(4326).MustSetCoords(geom.Coord{longitude, latitude})
	data := climatMeterData{{{Location: point}}}

	if err := data.SetCrsTo(2056); err != nil {
		t.Fatalf("SetCrsTo(2056) error = %v", err)
	}
	if point.SRID() != 2056 || point.X() < 2000000 || point.X() > 3000000 || point.Y() < 1000000 || point.Y() > 1400000 {
		t.Fatalf("LV95 point = SRID %d, coords %v", point.SRID(), point.Coords())
	}

	if err := data.SetCrsTo(4326); err != nil {
		t.Fatalf("SetCrsTo(4326) error = %v", err)
	}
	if point.SRID() != 4326 || math.Abs(point.X()-longitude) > 1e-7 || math.Abs(point.Y()-latitude) > 1e-7 {
		t.Errorf("round-trip point = SRID %d, coords %v; want SRID 4326 and [%v %v]", point.SRID(), point.Coords(), longitude, latitude)
	}
}
