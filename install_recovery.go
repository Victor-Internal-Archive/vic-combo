package main

import (
	"fmt"
	"image/color"
	"io"
	"math"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/os-vector/vector-gobot/pkg/vbody"
	"github.com/os-vector/vector-gobot/pkg/vscreen"
)

var spinner []string = []string{`-`, `\`, `|`, `/`}
var statusChan chan string
var currentPercentageChan chan string
var totalPercentageChan chan string
var totalRangeStart int
var totalRangeEnd int
var stopChan chan bool
var stoppedChan chan bool
var v2 bool

// percentage, is-bot-2.0
// [============] 20% = 1.0
// [=========] 20% = 2.0
func makePercentageString(percentage int) string {
	var barsMax int
	if v2 {
		barsMax = 11
	} else {
		barsMax = 14
	}
	var percentageBar string = "["
	barsCount := int(math.Round(float64(percentage) / float64(100) * float64(barsMax)))
	emptyCount := barsMax - barsCount
	for i := 1; i <= barsCount; i++ {
		if barsCount == i {
			percentageBar += "M"
		} else {
			percentageBar += "#"
		}
	}
	for range emptyCount {
		percentageBar += "="
	}
	percentageBar += "] " + strconv.Itoa(percentage) + "%"
	return percentageBar
}

func updateStatus(status string) {
	select {
	case statusChan <- status:
	default:
	}
}

func updateCurrentPercentage(percentage int) {
	percentageString := makePercentageString(percentage)
	select {
	case currentPercentageChan <- percentageString:
	default:
	}
}

func updateTotalPercentage(percentage int) {
	if totalRangeEnd == 0 {
		return
	}
	totalRange := totalRangeEnd - totalRangeStart
	totalPercentage := int(math.Round(float64(percentage)/float64(100)*float64(totalRange))) + totalRangeStart
	percentageString := makePercentageString(totalPercentage)
	select {
	case totalPercentageChan <- percentageString:
	default:
	}
}

func updateTotalPercentageRange(start, end int) {
	totalRangeStart = start
	totalRangeEnd = end
}

func displayRenderer() {
	var status string
	var totalPercentage string
	var currentPercentage string
	var stop bool
	var currentSpinny int
	go func() {
		// cursed
		for status = range statusChan {
		}
	}()
	go func() {
		for totalPercentage = range totalPercentageChan {
		}
	}()
	go func() {
		for currentPercentage = range currentPercentageChan {
		}
	}()
	go func() {
		for stop = range stopChan {
		}
	}()
	for {
		newCurrentPercentage := strings.Replace(currentPercentage, "M", spinner[currentSpinny], -1)
		newTotalPercentage := strings.Replace(totalPercentage, "M", spinner[currentSpinny], -1)
		if currentSpinny == len(spinner)-1 {
			currentSpinny = 0
		} else {
			currentSpinny++
		}
		if stop {
			vscreen.SetScreen(vscreen.CreateTextImage("Done!"))
			vbody.SetLEDs(vbody.LED_GREEN, vbody.LED_GREEN, vbody.LED_GREEN)
			time.Sleep(time.Second * 5)
			select {
			case stoppedChan <- true:
			default:
			}
			break
		}
		var lines []vscreen.Line
		lines = append(lines, vscreen.Line{
			Text:  status,
			Color: color.RGBA{R: 0, G: 255, B: 0, A: 255},
		})
		lines = append(lines, vscreen.Line{
			Text:  newCurrentPercentage,
			Color: color.RGBA{R: 255, G: 255, B: 255, A: 255},
		})
		lines = append(lines, vscreen.Line{
			Text:  "",
			Color: color.RGBA{R: 255, G: 255, B: 255, A: 255},
		})
		lines = append(lines, vscreen.Line{
			Text:  "Total progress:",
			Color: color.RGBA{R: 255, G: 255, B: 255, A: 255},
		})
		lines = append(lines, vscreen.Line{
			Text:  newTotalPercentage,
			Color: color.RGBA{R: 255, G: 255, B: 255, A: 255},
		})
		vscreen.SetScreen(vscreen.CreateTextImageFromLines(lines))
		time.Sleep(time.Millisecond * 200)
	}
}

func sizeOfGzipContents(zippy string) int {
	file, err := os.Open(zippy)
	if err != nil {
		fmt.Println("sizeOfGzipContents open err:", err)
		return 0
	}
	defer file.Close()

	_, err = file.Seek(-4, io.SeekEnd)
	if err != nil {
		fmt.Println("sizeOfGzipContents seek err:", err)
		return 0
	}

	buf := make([]byte, 4)
	_, err = file.Read(buf)
	if err != nil {
		fmt.Println("sizeOfGzipContents read err:", err)
		return 0
	}

	size := int(buf[0]) | int(buf[1])<<8 | int(buf[2])<<16 | int(buf[3])<<24
	fmt.Println(size)
	return size
}

func dump(status, zip, dest string, percentageRangeStart, percentageRangeEnd int) {
	updateStatus(status)
	updateTotalPercentageRange(percentageRangeStart, percentageRangeEnd)
	var outputted int
	gzipSize := sizeOfGzipContents(zip)
	ifDD := exec.Command("/usr/bin/gzip", "-dc", zip)
	ofDD := exec.Command("/usr/bin/dd", "of="+dest)
	rc, err := ifDD.StdoutPipe()
	if err != nil {
		fmt.Println("dd pipe error", err)
		return
	}
	wr, err := ofDD.StdinPipe()

	done := make(chan struct{})

	go func() {
		defer close(done)
		bufSize := 1000000
		buf := make([]byte, bufSize)
		for {
			n, err := rc.Read(buf)
			if n > 0 {
				outputted += n
				percent := int(math.Round(float64(outputted) / float64(gzipSize) * 100))
				updateCurrentPercentage(percent)
				updateTotalPercentage(percent)
				_, werr := wr.Write(buf[:n])
				if werr != nil {
					fmt.Println("BUFFER WRITE ERROR:", werr)
					return
				}
			}
			if err != nil {
				if err != io.EOF {
					fmt.Println("READ ERROR:", err)
				}
				return
			}
		}
	}()

	if err := ifDD.Start(); err != nil {
		fmt.Println("ifDD start failed:", err)
		return
	}
	if err := ofDD.Start(); err != nil {
		fmt.Println("ofDD start failed:", err)
		return
	}

	<-done

	ifDD.Wait()
	wr.Close()
	ofDD.Wait()
}

func lights_for_rec_type() {
	switch RecType {
	case 0:
		vbody.SetLEDs(vbody.LED_GREEN, vbody.LED_GREEN, vbody.LED_GREEN)
	case 1:
		vbody.SetLEDs(vbody.LED_BLUE, vbody.LED_GREEN, vbody.LED_RED)
	}
}

func install_recovery() {
	statusChan = make(chan string)
	currentPercentageChan = make(chan string)
	totalPercentageChan = make(chan string)
	stopChan = make(chan bool)
	stoppedChan = make(chan bool, 1)
	vscreen.BlackOut()
	fchan := vbody.GetFrameChan()
	v2, _ = vscreen.IsMidas()
	go displayRenderer()
	time.Sleep(time.Second / 2)
	updateStatus("Starting...")
	lights_for_rec_type()

	time.Sleep(time.Second * 3)

	for frame := range fchan {
		if float64(frame.ChargerVoltage) < 3.4 {
			updateStatus("Put Vector on Charger!")
			vbody.SetLEDs(vbody.LED_RED, vbody.LED_OFF, vbody.LED_RED)
			time.Sleep(time.Second * 2)
			updateStatus("Try different bricks!")
			vbody.SetLEDs(vbody.LED_OFF, vbody.LED_RED, vbody.LED_OFF)
			time.Sleep(time.Second * 2)
		} else {
			updateStatus("Continuing...")
			lights_for_rec_type()
			time.Sleep(time.Second * 1)
			break
		}
	}

	updateCurrentPercentage(0)
	updateTotalPercentageRange(0, 100)
	updateTotalPercentage(0)

	if ShouldFlashAboot {
		flash_aboot()
	} else {
		vbody.SetLEDs(vbody.LED_OFF, vbody.LED_OFF, vbody.LED_GREEN)
		updateStatus("Skipping Aboot...")
		time.Sleep(time.Second)
	}

	switch RecType {
	case 0:
		unlock_rec()
	case 1:
		wireos_rec()
	}

	stopChan <- true
	<-stoppedChan

	CurrentList = Reboot_Create()
	CurrentList.Init()
}

func flash_aboot() {
	vbody.SetLEDs(vbody.LED_OFF, vbody.LED_OFF, vbody.LED_BLUE)
	dump("Writing ABOOT", "/anki/ankidev-signed.img.gz", "/dev/block/bootdevice/by-name/aboot", 0, 3)
}

func unlock_rec() {
	vbody.SetLEDs(vbody.LED_OFF, vbody.LED_BLUE, vbody.LED_GREEN)
	time.Sleep(time.Second)
	dump("Writing Recovery", "/anki/recovery.img.gz", "/dev/block/bootdevice/by-name/recovery", 4, 8)
	time.Sleep(time.Second)
	vbody.SetLEDs(vbody.LED_BLUE, vbody.LED_GREEN, vbody.LED_GREEN)
	dump("Writing RecoveryFS", "/anki/recoveryfs.img.gz", "/dev/block/bootdevice/by-name/recoveryfs", 9, 100)
}

func wireos_rec() {
	vbody.SetLEDs(vbody.LED_OFF, vbody.LED_BLUE, vbody.LED_GREEN)
	time.Sleep(time.Second)
	dump("Writing Recovery", "/anki/recovery.img.gz", "/dev/block/bootdevice/by-name/recovery", 4, 8)
	time.Sleep(time.Second)
	vbody.SetLEDs(vbody.LED_BLUE, vbody.LED_GREEN, vbody.LED_GREEN)
	dump("Writing RecoveryFS", "/anki/recoveryfswireos.img.gz", "/dev/block/bootdevice/by-name/recoveryfs", 9, 100)
}
