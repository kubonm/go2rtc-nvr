package go2rtc

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go2rtc-nvr/internal/config"
)

func TestDetails(t *testing.T) {
	agent := ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		agent = r.UserAgent()
		_, _ = w.Write([]byte(`{
			"yard":{"producers":[{"id":1,"format_name":"rtsp","protocol":"rtsp+tcp","remote_addr":"10.0.0.5:554","url":"rtsp://user:secret@10.0.0.5/hd","sdp":"v=0 secret",
				"medias":["video, recvonly, H264"],"bytes_recv":900,"receivers":[
					{"id":2,"codec":{"codec_name":"h264","codec_type":"video","level":51,"profile":"Main"},"bytes":700},
					{"id":3,"codec":{"codec_name":"pcm_alaw","codec_type":"audio","sample_rate":8000},"bytes":100}]},
				{"url":"ffmpeg:yard#audio=aac"}],
			 "consumers":[
				{"format_name":"mp4","user_agent":"go2rtc-nvr","remote_addr":"10.0.0.9:1","senders":[{"codec":{},"drops":4},{"codec":7,"drops":1}]},
				{"format_name":"webrtc","user_agent":"go2rtc-nvr"},{"format_name":"rtsp","user_agent":"HomeAssistant/2026.12"},{"format_name":"rtsp"}]},
			"old":{"producers":[{"url":"tapo://x","medias":["audio, recvonly, PCMA/8000"],"receivers":[{"codec":"PCMA/8000/2","bytes":50},{"codec":"H265","bytes":60}]}],"consumers":null},
			"rests":{"producers":[{"url":"rtsp://10.0.0.6/x"}],"consumers":null}}`))
	}))
	defer srv.Close()
	got, err := NewClient().Details(context.Background(), config.Server{URL: srv.URL}, "yard", "old", "rests", "gone")
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(got)
	const want = `{"old":{"sources":[{"kind":"tapo","connected":true,"bytes":110,"tracks":[{"kind":"audio","codec":"G.711 A-law","rate":8000,"channels":2},{"kind":"video","codec":"H.265"}]}],"viewers":[]},` +
		`"rests":{"sources":[{"kind":"rtsp","connected":false,"bytes":0}],"viewers":[]},` +
		`"yard":{"sources":[{"kind":"rtsp","connected":true,"protocol":"rtsp+tcp","bytes":900,"tracks":[{"kind":"video","codec":"H.264","profile":"Main"},{"kind":"audio","codec":"G.711 A-law","rate":8000}]},{"kind":"ffmpeg","connected":false,"bytes":0}],` +
		`"viewers":[{"who":"nvr","format":"mp4","drops":5},{"who":"browser","format":"webrtc","drops":0},{"who":"Home Assistant","format":"rtsp","drops":0},{"who":"","format":"rtsp","drops":0}]}}`
	if string(raw) != want {
		t.Errorf("got  %s\nwant %s", raw, want)
	}
	if strings.Contains(string(raw), "secret") || strings.Contains(string(raw), "10.0.0") {
		t.Error("logins or addresses got out")
	}
	if agent != userAgent {
		t.Errorf("the NVR calls itself %q", agent)
	}
}
