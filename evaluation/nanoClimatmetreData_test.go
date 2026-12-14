package evaluation

import (
	"strings"
	"testing"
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
