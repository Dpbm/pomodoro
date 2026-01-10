package main
import ( 
	"log"
	"time" 
	"flag"

   "github.com/gen2brain/beeep"
    "github.com/charmbracelet/bubbles/timer"
    tea "github.com/charmbracelet/bubbletea"
)

const (
	defaultFocusTime = time.Minute * 20
	defaultRelaxTime = time.Minute * 5
)

const (
	finishedFocus = "Finished Focus session, now relax!"
	finishedRelax = "Finished Relaxation session, back to work!"
)

type arguments struct{
	FocusTime *time.Duration 
	RelaxTime *time.Duration
	StartFocus bool
}


type model struct{
	timer timer.Model
	isFocusTime bool
	focusTime *time.Duration
	relaxTime *time.Duration
}

func newModel(args *arguments) model {
	argsData := *args
	m := model {
		timer: timer.New(*args.FocusTime),
		isFocusTime: argsData.StartFocus,
		focusTime: argsData.FocusTime,
		relaxTime: argsData.RelaxTime,
	}
	
	
	if !argsData.StartFocus {
		m.timer.Timeout = *argsData.RelaxTime
	}

	return m
}

func (m model) alert(text string){
	beeep.Alert("Finished timer", text, "")	
}


func (m *model) switchTimer() tea.Cmd {
	m.isFocusTime = !m.isFocusTime

	if m.isFocusTime{
		m.timer.Timeout = *m.focusTime
		m.alert(finishedRelax)
	}else{
		m.timer.Timeout = *m.relaxTime
		m.alert(finishedFocus)
	}
	return m.Init()
}

func (m model) Init() tea.Cmd {
	return m.timer.Init()
}

func (m *model) restart() {
	if m.isFocusTime{
		m.timer.Timeout = *m.focusTime
	}else{
		m.timer.Timeout = *m.relaxTime
	}
}

func (m *model) next() tea.Cmd {
	return func() tea.Msg {
		return timer.TimeoutMsg{ID:m.timer.ID()}
	}
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	switch msg := msg.(type){
	case timer.TickMsg, timer.StartStopMsg:
		var cmd tea.Cmd
		m.timer, cmd = m.timer.Update(msg)
		return m, cmd

	case timer.TimeoutMsg:
		cmd := m.switchTimer()
		return m, cmd

	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC, tea.KeyEsc:
			return m, tea.Quit
		case tea.KeySpace:
			return m, m.timer.Toggle()
		case tea.KeyBackspace:
			m.restart()
		case tea.KeyCtrlN:
			cmd := m.next()
			return m, cmd
		}

	}
	return m, nil
}

func (m model) View() string{
	
	s := ""
	stopped := !m.timer.Running() && !m.timer.Timedout()
	if stopped && m.isFocusTime {
		s += "Stopped focus session."
	}else if stopped && !m.isFocusTime {
		s += "Stopped relax session."
	}else if m.isFocusTime {
		s += "Focus for "
		s += m.timer.View()
	}else {
		s += "Relax for "
		s += m.timer.View()
	}


	return s
}

func main(){

	durationFocus := flag.Duration("focus", defaultFocusTime, "Focus time span")
	durationRelax := flag.Duration("relax", defaultRelaxTime, "Relax time span")
	startFocus := flag.Bool("focusfirst", true, "Start by the Focus time")
	flag.Parse()

	args := arguments{
		FocusTime: durationFocus,
		RelaxTime: durationRelax,
		StartFocus: *startFocus,
	}
	
	app := tea.NewProgram(newModel(&args))
	if _, err := app.Run(); err != nil {
		log.Fatal(err)
	}	

}
