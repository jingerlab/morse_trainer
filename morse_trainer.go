package main

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gopxl/beep"
	"github.com/gopxl/beep/speaker"
)

var morseMap = map[string]string{
	"A": ".-", "B": "-...", "C": "-.-.", "D": "-..", "E": ".",
	"F": "..-.", "G": "--.", "H": "....", "I": "..", "J": ".---",
	"K": "-.-", "L": ".-..", "M": "--", "N": "-.", "O": "---",
	"P": ".--.", "Q": "--.-", "R": ".-.", "S": "...", "T": "-",
	"U": "..-", "V": "...-", "W": ".--", "X": "-..-", "Y": "-.--", "Z": "--..",
	"1": ".----", "2": "..---", "3": "...--", "4": "....-", "5": ".....",
	"6": "-....", "7": "--...", "8": "---..", "9": "----.", "0": "-----",
}

// Separate lists to control the exact probability distribution of letter vs number drills
var pureLetters = []string{
	"A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M",
	"N", "O", "P", "Q", "R", "S", "T", "U", "V", "W", "X", "Y", "Z",
}
var pureNumbers = []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "0"}

var fallbackWords = []string{"RADIO", "SIGNAL", "CODE", "CQ", "SOS", "TEST", "NET", "TOWER", "DATA", "WAVE"}

const (
	SampleRate = 44100
	Frequency  = 700.0
	UnitTime   = 80 // 80ms baseline dot length (~15 WPM)
)

type BufferStreamer struct {
	samples [][2]float64
	idx     int
}

func (bs *BufferStreamer) Stream(samples [][2]float64) (n int, ok bool) {
	if bs.idx >= len(bs.samples) {
		return 0, false
	}
	n = copy(samples, bs.samples[bs.idx:])
	bs.idx += n
	return n, true
}

func (bs *BufferStreamer) Err() error { return nil }

func generateToneSamples(ms int) [][2]float64 {
	numSamples := (SampleRate * ms) / 1000
	buf := make([][2]float64, numSamples)
	for i := 0; i < numSamples; i++ {
		t := float64(i) / float64(SampleRate)
		val := math.Sin(2.0 * math.Pi * Frequency * t)
		buf[i][0] = val
		buf[i][1] = val
	}
	return buf
}

func generateSilenceSamples(ms int) [][2]float64 {
	numSamples := (SampleRate * ms) / 1000
	return make([][2]float64, numSamples)
}

func buildWordStreamer(word string) beep.Streamer {
	var allSamples [][2]float64

	for i, char := range word {
		code, exists := morseMap[string(char)]
		if !exists {
			continue
		}

		for j, signal := range code {
			if signal == '.' {
				allSamples = append(allSamples, generateToneSamples(UnitTime)...)
			} else if signal == '-' {
				allSamples = append(allSamples, generateToneSamples(UnitTime*3)...)
			}

			if j < len(code)-1 {
				allSamples = append(allSamples, generateSilenceSamples(UnitTime)...)
			}
		}

		if i < len(word)-1 {
			allSamples = append(allSamples, generateSilenceSamples(UnitTime*3)...)
		}
	}
	allSamples = append(allSamples, generateSilenceSamples(UnitTime)...)
	return &BufferStreamer{samples: allSamples}
}

func playVisualTimeline(word string, hideLetters bool) {
	fmt.Print("Visual Signal:   ")

	for i, char := range word {
		code, exists := morseMap[string(char)]
		if !exists {
			continue
		}

		if hideLetters {
			fmt.Print("(")
		} else {
			fmt.Printf("[%s: ", string(char))
		}

		for j, signal := range code {
			fmt.Printf("%c", signal)

			var dur int
			if signal == '.' {
				dur = UnitTime
			} else {
				dur = UnitTime * 3
			}
			time.Sleep(time.Duration(dur) * time.Millisecond)

			if j < len(code)-1 {
				time.Sleep(time.Duration(UnitTime) * time.Millisecond)
			}
		}

		if hideLetters {
			fmt.Print(") ")
		} else {
			fmt.Print("] ")
		}

		if i < len(word)-1 {
			time.Sleep(time.Duration(UnitTime*3) * time.Millisecond)
		}
	}
	fmt.Println()
}

func loadExtendedWords() {
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		cacheDir = os.TempDir()
	}
	targetFile := filepath.Join(cacheDir, "morse_words_go.txt")

	if _, err := os.Stat(targetFile); os.IsNotExist(err) {
		fmt.Println("📥 First launch: Downloading extensive offline word database...")
		resp, err := http.Get("https://raw.githubusercontent.com/first20hours/google-10000-english/master/google-10000-english-usa-no-swears-medium.txt")
		if (err == nil) && (resp.StatusCode == http.StatusOK) {
			defer resp.Body.Close()
			out, err := os.Create(targetFile)
			if err == nil {
				_, _ = io.Copy(out, resp.Body)
				out.Close()
			}
		}
	}

	file, err := os.Open(targetFile)
	if err != nil {
		return
	}
	defer file.Close()

	var dynamicList []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		word := strings.TrimSpace(strings.ToUpper(scanner.Text()))
		if len(word) >= 3 && len(word) <= 5 {
			dynamicList = append(dynamicList, word)
		}
	}

	if len(dynamicList) > 0 {
		fallbackWords = dynamicList
	}
}

func runReadMode(isWordMode bool) {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("\033[H\033[2J")
		target := ""

		if isWordMode {
			target = fallbackWords[rand.Intn(len(fallbackWords))]
		} else {
			// Numbers reduced significantly: Letters appear 95% of the time, Numbers only 5%
			if rand.Float64() < 0.05 {
				target = pureNumbers[rand.Intn(len(pureNumbers))]
			} else {
				target = pureLetters[rand.Intn(len(pureLetters))]
			}
		}

		fmt.Printf("=== READ MODE (%s) ===\n", map[bool]string{true: "WORDS", false: "LETTERS"}[isWordMode])
		fmt.Println("Listen and watch the signal generate. Type 'exit' to quit.\n")
		fmt.Println("📡 Transmitting unified signal...")

		wordStream := buildWordStreamer(target)
		done := make(chan struct{})

		speaker.Play(beep.Seq(wordStream, beep.Callback(func() {
			close(done)
		})))

		playVisualTimeline(target, true)
		<-done

		fmt.Print("\nYour Translation: ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(strings.ToUpper(input))

		if input == "EXIT" {
			break
		}

		var expectedBuilder []string
		for _, c := range target {
			expectedBuilder = append(expectedBuilder, fmt.Sprintf("%s (%s)", string(c), morseMap[string(c)]))
		}

		if input == target {
			fmt.Printf("🟢 CORRECT! -> It was: %s\n", strings.Join(expectedBuilder, " "))
			time.Sleep(2 * time.Second)
		} else {
			// Extended error window: gives you 8 seconds to process the answer visually
			fmt.Printf("🔴 INCORRECT! -> Transmission was actually: %s\n", strings.Join(expectedBuilder, " "))
			fmt.Println("Reviewing error window open for 8 seconds...")
			time.Sleep(8 * time.Second)
		}
	}
}

func runWriteMode(isWordMode bool) {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("\033[H\033[2J")
		target := ""

		if isWordMode {
			target = fallbackWords[rand.Intn(len(fallbackWords))]
		} else {
			if rand.Float64() < 0.05 {
				target = pureNumbers[rand.Intn(len(pureNumbers))]
			} else {
				target = pureLetters[rand.Intn(len(pureLetters))]
			}
		}

		var expectedBuilder []string
		for _, c := range target {
			expectedBuilder = append(expectedBuilder, morseMap[string(c)])
		}
		expectedCode := strings.Join(expectedBuilder, " ")

		fmt.Printf("=== WRITE MODE (%s) ===\n", map[bool]string{true: "WORDS", false: "LETTERS"}[isWordMode])
		fmt.Printf("TARGET TEXT: [ %s ]\n", target)
		fmt.Println("Type '.' and '-' (separate characters with spaces). Type 'exit' to quit.\n")

		fmt.Print("Key the Morse Code: ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if strings.ToUpper(input) == "EXIT" {
			break
		}

		cleanInput := strings.ReplaceAll(input, " ", "")
		cleanExpected := strings.ReplaceAll(expectedCode, " ", "")

		if input == expectedCode || cleanInput == cleanExpected {
			fmt.Println("🟢 PERFECT TRANSMISSION!")
		} else {
			fmt.Printf("🔴 SIGNAL MISMATCH!\nKeyed:    '%s'\nExpected: '%s'\n", input, expectedCode)
		}

		// Playback optimization: Always outputs the correct target tone sequence right after entry check
		fmt.Println("🔊 Playing correct reference signal rhythm...")
		wordStream := buildWordStreamer(target)
		done := make(chan struct{})
		speaker.Play(beep.Seq(wordStream, beep.Callback(func() { close(done) })))

		playVisualTimeline(target, false)
		<-done

		if input == expectedCode || cleanInput == cleanExpected {
			time.Sleep(2 * time.Second)
		} else {
			fmt.Println("Reviewing error structure for 8 seconds...")
			time.Sleep(8 * time.Second)
		}
	}
}

func main() {
	rand.Seed(time.Now().UnixNano())
	sr := beep.SampleRate(SampleRate)

	if err := speaker.Init(sr, sr.N(time.Millisecond*20)); err != nil {
		fmt.Println("Audio system error:", err)
		return
	}

	loadExtendedWords()

	for {
		fmt.Print("\033[H\033[2J")
		fmt.Println("=========================================")
		fmt.Println("  VISUAL SYNCHRONIZED MORSE CODE TRAINER ")
		fmt.Println("=========================================")
		fmt.Printf(" [ Word Bank Status: Loaded %d Words ]\n", len(fallbackWords))
		fmt.Println("1. Read Mode - Letters (95% Alpha, 5% Num)")
		fmt.Println("2. Read Mode - Words")
		fmt.Println("3. Write Mode - Letters")
		fmt.Println("4. Write Mode - Words")
		fmt.Println("5. Exit")
		fmt.Println("=========================================")
		fmt.Print("Select Mode (1-5): ")

		reader := bufio.NewReader(os.Stdin)
		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		switch choice {
		case "1":
			runReadMode(false)
		case "2":
			runReadMode(true)
		case "3":
			runWriteMode(false)
		case "4":
			runWriteMode(true)
		case "5":
			return
		}
	}
}
