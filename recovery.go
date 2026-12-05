package main

import (
	"bufio"
	"fmt"
	"image/color"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/os-vector/vector-gobot/pkg/vbody"
	"github.com/os-vector/vector-gobot/pkg/vscreen"
)

// program which will run in recovery partition

var CurrentList *List
var ScreenInited bool
var BodyInited bool
var MaxTM uint32
var MinTM uint32
var StopListening bool
var HangBody bool

var RecType int = 0
var ShouldFlashAboot bool = true

type List struct {
	Info      string
	InfoColor color.Color
	Lines     []vscreen.Line
	// len and position start with 1
	Len       int
	Position  int
	ClickFunc []func()
	inited    bool
}

func (c *List) MoveDown() {
	if c.Len == c.Position {
		c.Position = 1
	} else {
		c.Position = c.Position + 1
	}
	c.UpdateScreen()
}

func (c *List) MoveUp() {
	// i'm not sure how to determine direction from the encoders, so i am doing always down
	fmt.Println("up")
}

func (c *List) UpdateScreen() {
	var linesShow []vscreen.Line
	// if info, have list go to bottom
	// 7 lines fit comfortably on screen
	if c.Info != "" {
		newLine := vscreen.Line{
			Text:  c.Info,
			Color: c.InfoColor,
		}
		linesShow = append(linesShow, newLine)
		numOfSpaces := 7 - c.Len
		if numOfSpaces < 0 {
			panic("too many items in list" + fmt.Sprint(numOfSpaces))
		}
		for i := 2; i < numOfSpaces; i++ {
			newLine = vscreen.Line{
				Text:  " ",
				Color: c.InfoColor,
			}
			linesShow = append(linesShow, newLine)
		}
	}
	for i, line := range c.Lines {
		var newLine vscreen.Line
		if i == c.Position-1 {
			newLine.Text = "> " + line.Text
			newLine.Color = line.Color
		} else {
			newLine.Text = "  " + line.Text
			newLine.Color = line.Color
		}
		linesShow = append(linesShow, newLine)
	}
	scrnData := vscreen.CreateTextImageFromLines(linesShow)
	vscreen.SetScreen(scrnData)
}

func (c *List) Init() {
	c.Position = 1
	c.Len = len(c.Lines)
	if !BodyInited {
		vbody.InitSpine()
		InitFrameGetter()
		BodyInited = true
	}
	if !ScreenInited {
		vscreen.InitLCD()
		vscreen.BlackOut()
		ScreenInited = true
	}
	vbody.SetLEDs(0xFF00FF, 0xFFFF00, 0xFF00FF)
	c.UpdateScreen()
	c.inited = true
}

func ListenToBody() {
	if !CurrentList.inited {
		fmt.Println("error: init list before listening dummy")
		os.Exit(1)
	}
	for {
		if StopListening {
			fmt.Println("not listening anymore")
			StopListening = false
			return
		}
		if !CurrentList.inited || HangBody {
			for {
				time.Sleep(time.Second / 5)
				if CurrentList.inited && !HangBody {
					break
				}
			}
		}
		frame := GetFrame()
		if frame.ButtonState {
			CurrentList.ClickFunc[CurrentList.Position-1]()
			time.Sleep(time.Second / 3)
		}
		for i, enc := range frame.Encoders {
			if i > 1 {
				// only read wheels
				break
			}
			if enc.DLT < -1 {
				stopTimer := false
				stopWatch := false
				go func() {
					timer := 0
					for {
						if StopListening {
							fmt.Println("not listening anymore")
							StopListening = false
							return
						}
						if stopTimer {
							break
						}
						if timer == 30 {
							CurrentList.MoveDown()
							stopWatch = true
							break
						}
						timer = timer + 1
						time.Sleep(time.Millisecond * 10)
					}
				}()
				for {
					if StopListening {
						fmt.Println("not listening anymore")
						StopListening = false
						return
					}
					frame = GetFrame()
					if stopWatch {
						break
					}
					if frame.Encoders[i].DLT == 0 {
						stopTimer = true
						break
					}
				}
			}
		}
		time.Sleep(time.Millisecond * 10)
	}
}

func Reboot_Do() {
	scrnData := vscreen.CreateTextImage("Rebooting...")
	vscreen.SetScreen(scrnData)
	StopListening = true
	time.Sleep(time.Second / 2)
	vbody.StopSpine()
	vscreen.StopLCD()
	exec.Command("/bin/bash", "-c", "reboot recovery").Run()
}

func Reboot_Create() *List {
	// "ARE YOU SURE?"
	var Reboot List

	Reboot.Info = "Reboot?"
	Reboot.InfoColor = color.RGBA{0, 255, 0, 255}
	Reboot.ClickFunc = []func(){
		Reboot_Do,
		func() {
			CurrentList = Recovery_Create()
			CurrentList.Init()
		},
	}

	Reboot.Lines = []vscreen.Line{
		{
			Text:  "Yes",
			Color: color.RGBA{255, 255, 255, 255},
		},
		{
			Text:  "No",
			Color: color.RGBA{255, 255, 255, 255},
		},
	}

	return &Reboot
}

func Rebooter() {
	CurrentList = Reboot_Create()
	CurrentList.Init()
}

func Fix920_Do() {
	vscreen.SetScreen(vscreen.CreateTextImage("Fixing 920..."))
	exec.Command("/usr/bin/bash", "-c", "dd if=/dev/zero of=/dev/block/bootdevice/by-name/userdata").Run()
	exec.Command("/usr/bin/bash", "-c", "dd if=/dev/zero of=/dev/block/bootdevice/by-name/switchboard").Run()
	Reboot_Do()
}

func Fix920_Create() *List {
	// "ARE YOU SURE?"
	var Reboot List

	Reboot.Info = "Fix 920?"
	Reboot.InfoColor = color.RGBA{0, 255, 0, 255}
	Reboot.ClickFunc = []func(){
		Fix920_Do,
		func() {
			CurrentList = Recovery_Create()
			CurrentList.Init()
		},
	}

	Reboot.Lines = []vscreen.Line{
		{
			Text:  "Yes",
			Color: color.RGBA{255, 255, 255, 255},
		},
		{
			Text:  "No",
			Color: color.RGBA{255, 255, 255, 255},
		},
	}

	return &Reboot
}

func Fix920() {
	CurrentList = Fix920_Create()
	CurrentList.Init()
}

func ClearUserData_Do() {
	vscreen.SetScreen(vscreen.CreateTextImage("Clearing User Data..."))
	exec.Command("/bin/bash", "-c", "blkdiscard -s /dev/block/bootdevice/by-name/userdata").Run()
	exec.Command("/bin/bash", "-c", "blkdiscard -s /dev/block/bootdevice/by-name/switchboard").Run()
	Reboot_Do()
}

func ClearUserData_Create() *List {
	// "ARE YOU SURE?"
	var Reboot List

	Reboot.Info = "Clear user data?"
	Reboot.InfoColor = color.RGBA{0, 255, 0, 255}
	Reboot.ClickFunc = []func(){
		ClearUserData_Do,
		func() {
			CurrentList = Recovery_Create()
			CurrentList.Init()
		},
	}

	Reboot.Lines = []vscreen.Line{
		{
			Text:  "Yes",
			Color: color.RGBA{255, 255, 255, 255},
		},
		{
			Text:  "No",
			Color: color.RGBA{255, 255, 255, 255},
		},
	}

	return &Reboot
}

func ClearUserData() {
	CurrentList = ClearUserData_Create()
	CurrentList.Init()
}

func Install_WireOS_Recovery_Create() *List {
	// "ARE YOU SURE?"
	var Reboot List
	RecType = 1
	Reboot.Info = "Install WireRec?"
	Reboot.InfoColor = color.RGBA{0, 255, 0, 255}
	Reboot.ClickFunc = []func(){
		install_recovery,
		func() {
			CurrentList = Recovery_Create()
			CurrentList.Init()
		},
	}

	Reboot.Lines = []vscreen.Line{
		{
			Text:  "Yes",
			Color: color.RGBA{255, 255, 255, 255},
		},
		{
			Text:  "No",
			Color: color.RGBA{255, 255, 255, 255},
		},
	}

	return &Reboot
}

func Install_WireOS_Recovery() {
	CurrentList = Install_WireOS_Recovery_Create()
	CurrentList.Init()
}

func Install_Unlocked_Recovery_Create() *List {
	// "ARE YOU SURE?"
	var Reboot List
	RecType = 0
	Reboot.Info = "Install Unlock?"
	Reboot.InfoColor = color.RGBA{0, 255, 0, 255}
	Reboot.ClickFunc = []func(){
		install_recovery,
		func() {
			CurrentList = Recovery_Create()
			CurrentList.Init()
		},
	}

	Reboot.Lines = []vscreen.Line{
		{
			Text:  "Yes",
			Color: color.RGBA{255, 255, 255, 255},
		},
		{
			Text:  "No",
			Color: color.RGBA{255, 255, 255, 255},
		},
	}

	return &Reboot
}

func Install_Unlocked_Recovery() {
	CurrentList = Install_Unlocked_Recovery_Create()
	CurrentList.Init()
}

func DetectButtonPress() {
	// for functions which show on screen, but aren't lists. hangs ListenToBody, returns when button is presed
	for {
		frame := GetFrame()
		if frame.ButtonState {
			return
		}
		time.Sleep(time.Millisecond * 10)
	}

}

func Recovery_Tools_Create() *List {
	var Test List

	Test.Info = "Utilities"
	Test.InfoColor = color.RGBA{0, 255, 0, 255}

	Test.ClickFunc = []func(){
		Install_Unlocked_Recovery,
		Install_WireOS_Recovery,
	}

	Test.Lines = []vscreen.Line{
		{
			Text:  "Unlock Vector",
			Color: color.RGBA{255, 255, 255, 255},
		},
		{
			Text:  "WireOS Recovery",
			Color: color.RGBA{255, 255, 255, 255},
		},
	}

	return &Test
}

func Recovery_Tools_Do() {
	CurrentList = Recovery_Tools_Create()
	CurrentList.Init()
}

func Utility_Create() *List {
	var Test List

	Test.Info = "Utilities"
	Test.InfoColor = color.RGBA{0, 255, 0, 255}

	Test.ClickFunc = []func(){
		ClearUserData,
		Fix920,
	}

	Test.Lines = []vscreen.Line{
		{
			Text:  "Clear user data",
			Color: color.RGBA{255, 255, 255, 255},
		},
		{
			Text:  "Fix 920",
			Color: color.RGBA{255, 255, 255, 255},
		},
	}

	return &Test
}

func Utility_Do() {
	CurrentList = Utility_Create()
	CurrentList.Init()
}

func Recovery_Create() *List {
	var Test List

	Test.Info = "Unlock Utility Menu"
	Test.InfoColor = color.RGBA{0, 255, 0, 255}

	Test.ClickFunc = []func(){
		Recovery_Tools_Do,
		func() { Utility_Do() },
		Rebooter,
	}

	Test.Lines = []vscreen.Line{
		{
			Text:  "Recovery Tools",
			Color: color.RGBA{255, 255, 255, 255},
		},
		{
			Text:  "Utilities",
			Color: color.RGBA{255, 255, 255, 255},
		},
		{
			Text:  "Reboot",
			Color: color.RGBA{255, 255, 255, 255},
		},
	}

	return &Test
}

func TestIfBodyWorking() {
	// if body isn't working, start anki processes
	err := vbody.InitSpine()
	if err != nil {
		vscreen.InitLCD()
		vscreen.BlackOut()
		data := vscreen.CreateTextImage("Error! Not able to communicate with the body. Restart and try again...")
		vscreen.SetScreen(data)
		vbody.StopSpine()
		vscreen.StopLCD()
	} else {
		BodyInited = true
	}
}

func check_aboot() {
	cmd := exec.Command("cat", "/proc/cmdline")
	stdout, _ := cmd.StdoutPipe()
	cmd.Start()
	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(line, "anki.dev") {
			fmt.Println("Not Flashing Aboot")
			ShouldFlashAboot = false
			break
		} else {
			fmt.Println("Will Flash Aboot")
			ShouldFlashAboot = true
			break
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Println("Error scanning cmdline:", err)
	}
}

func main() {
	check_aboot()
	TestIfBodyWorking()
	vbody.SetLEDs(vbody.LED_OFF, vbody.LED_OFF, 0xFF00FF)
	vbody.SetMotors(0, 0, -100, -100)
	time.Sleep(time.Second)
	vbody.SetLEDs(vbody.LED_OFF, 0xFFFF00, 0xFF00FF)
	vbody.SetMotors(0, 0, 0, 0)
	time.Sleep(time.Second)
	vbody.SetLEDs(0xFF00FF, 0xFFFF00, 0xFF00FF)
	time.Sleep(time.Second)
	vbody.SetMotors(0, 0, 0, 150)
	go func() {
		vbody.SetLEDs(0xFF00FF, vbody.LED_OFF, 0xFF00FF)
		time.Sleep(time.Second / 2)
		vbody.SetLEDs(vbody.LED_OFF, 0xFFFF00, vbody.LED_OFF)
		time.Sleep(time.Second / 2)
		vbody.SetLEDs(0xFF00FF, vbody.LED_OFF, 0xFF00FF)
		time.Sleep(time.Second / 2)
		vbody.SetMotors(0, 0, 0, 0)
	}()
	CurrentList = Recovery_Create()
	CurrentList.Init()
	fmt.Println("started")
	InitFrameGetter()
	ListenToBody()
}
