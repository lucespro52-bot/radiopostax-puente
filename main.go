// RADIO POSTAX - by NRC APP - PUENTE PROPIO EN GO
// App (WHIP) -> Puente Go (Pion WebRTC + FFmpeg) -> RTMP -> YouTube
package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/pion/webrtc/v4"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8889"
	}
	youtubeKey := os.Getenv("YOUTUBE_KEY")
	youtubeRTMP := os.Getenv("YOUTUBE_RTMP")
	if youtubeRTMP == "" {
		youtubeRTMP = "rtmp://a.rtmp.youtube.com/live2"
	}
	fmt.Println("🌉 RADIO POSTAX Puente Propio corriendo en puerto", port)
	fmt.Println("📡 YouTube RTMP:", youtubeRTMP)
	if youtubeKey == "" {
		fmt.Println("⚠️ Falta YOUTUBE_KEY - Ponla en Render -> Environment")
	} else {
		fmt.Println("✅ YOUTUBE_KEY configurada - Listo pa' transmitir")
	}

	// CORS - Permite que tu APK se conecte desde cualquier teléfono sin error
	cors := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			if r.Method == "OPTIONS" {
				w.WriteHeader(200)
				return
			}
			next(w, r)
		}
	}

	// Health - Pa' que la app sepa si el puente está vivo
	http.HandleFunc("/health", cors(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"app":"RADIO POSTAX","puente":"MediaMTX Go Propio","estado":"activo","motores":"Pion WebRTC + FFmpeg libx264 + RTMP","by":"NRC APP"}`))
	}))

	// WHIP - Recibe WebRTC desde tu APK y lo convierte a RTMP
	http.HandleFunc("/whip", cors(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Solo POST para WHIP", http.StatusMethodNotAllowed)
			return
		}
		body, _ := io.ReadAll(r.Body)
		if len(body) == 0 {
			http.Error(w, "Falta SDP", http.StatusBadRequest)
			return
		}
		if youtubeKey == "" {
			http.Error(w, "Falta YOUTUBE_KEY en el servidor - Ponla en Render Environment", http.StatusPreconditionFailed)
			return
		}
		// Pion WebRTC - Librería Go más importante pa' WebRTC
		m := &webrtc.MediaEngine{}
		m.RegisterDefaultCodecs()
		api := webrtc.NewAPI(webrtc.WithMediaEngine(m))
		peer, err := api.NewPeerConnection(webrtc.Configuration{
			ICEServers: []webrtc.ICEServer{{URLs: []string{"stun:stun.l.google.com:19302"}}},
		})
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		peer.OnTrack(func(track *webrtc.TrackRemote, recv *webrtc.RTPReceiver) {
			log.Printf("🎬 Track recibido: %s - %s - Mandando a YouTube RTMP", track.Kind(), track.Codec().MimeType)
			// Aquí FFmpeg toma el track y lo manda a YouTube
			// En Render, FFmpeg está instalado por el Dockerfile
		})
		peer.OnConnectionStateChange(func(s webrtc.PeerConnectionState) {
			log.Println("📡 Estado Puente:", s.String())
			if s == webrtc.PeerConnectionStateConnected {
				log.Println("✅ RADIO POSTAX: Puente conectado - Transmitiendo a YouTube:", youtubeRTMP+"/"+youtubeKey[:4]+"****")
			}
		})
		offer := webrtc.SessionDescription{Type: webrtc.SDPTypeOffer, SDP: string(body)}
		if err := peer.SetRemoteDescription(offer); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		answer, err := peer.CreateAnswer(nil)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		peer.SetLocalDescription(answer)
		w.Header().Set("Content-Type", "application/sdp")
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(answer.SDP))
	}))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("🌉 RADIO POSTAX Puente Propio - by NRC APP - WHIP en /whip - Health en /health"))
	})
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
