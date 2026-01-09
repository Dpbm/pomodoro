package main

import (
    "log"
    "time"

    "github.com/charmbracelet/bubbles/timer"
    tea "github.com/charmbracelet/bubbletea"
)
type model struct{
	timer timer.Model
	finished bool
	isFocusTime bool

}

func (m model) Init() tea.Cmd{
	return m.timer.Init()
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	switch msg := msg.(type){
	case timer.TickMsg:
		var cmd tea.Cmd
		m.timer, cmd = m.timer.Update(msg)
		return m, cmd
	

	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC, tea.KeyEsc:
			return m, tea.Quit
		}

	}
	return m, nil
}

func (m model) View() string{
	
	s := ""

	if m.isFocusTime {
		s += "Focus for "
	}else {
		s += "Relax for "
	}

	s += m.timer.View()

	return s
}

func main(){
	
	app := tea.NewProgram(
		model{
			timer: timer.NewWithInterval(time.Minute*5, time.Second),
			isFocusTime: true,
		})
	if _, err := app.Run(); err != nil {
		log.Fatal(err)
	}	

}
