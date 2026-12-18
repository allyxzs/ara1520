package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

const agentID = "ara1520"
const port = 15200

var disclaimers = map[string]string{
	"en": "Honest limits: an organizer for minutes you write, not legal advice and not an official record. Formal validity of minutes depends on your bylaws, internal rules and applicable law — confirm requirements with a qualified professional when it matters.",
	"pt": "Limites honestos: organizador das atas que você escreve, não é aconselhamento jurídico nem registro oficial. A validade formal de uma ata depende da convenção, do regimento e da lei aplicável — confirme os requisitos com um profissional qualificado quando importar.",
	"es": "Límites honestos: organizador de las actas que escribes, no es asesoramiento jurídico ni registro oficial. La validez formal de un acta depende de los estatutos, el reglamento y la ley aplicable — confirma los requisitos con un profesional cualificado cuando importe.",
}

func main() {
	args := []string{}
	lang := "en"
	for i := 1; i < len(os.Args); i++ {
		if os.Args[i] == "--lang" && i+1 < len(os.Args) {
			lang = os.Args[i+1]
			i++
		} else {
			args = append(args, os.Args[i])
		}
	}
	if _, ok := disclaimers[lang]; !ok {
		lang = "en"
	}
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println(agentID + " 1.0.0")
	case "demo":
		res, err := Analyze(DemoInput())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(res.JSON())
		fmt.Fprintln(os.Stderr, disclaimers[lang])
	case "minutes":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: "+agentID+" minutes <file.json>")
			os.Exit(2)
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var in Input
		if err := json.Unmarshal(data, &in); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		res, err := Analyze(in)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(res.JSON())
	case "grafico":
		res, _ := Analyze(DemoInput())
		svg := GraficoSVG(res)
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(svg), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		} else {
			fmt.Print(svg)
		}
	case "serve":
		fmt.Printf("ARA 1520 Meeting Minutes Keeper at http://127.0.0.1:%d\n", port)
		if err := http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", port), handler()); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "usage: "+agentID+" [demo|minutes <file.json>|grafico [out.svg]|serve|--version] [--lang en|pt|es]")
		os.Exit(2)
	}
}
