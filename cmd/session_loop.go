package cmd

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/charmbracelet/glamour"
	"github.com/fatih/color"

	"github.com/jim-ww/itpec-sensei/core"
)

// printTags prints a question's tags, if any. Tags often give the answer away,
// so they are only shown once the answer has been revealed.
func printTags(q *core.Question) {
	if len(q.Tags) == 0 {
		return
	}
	fmt.Printf("Tags: %s\n", strings.Join(q.Tags, ", "))
}

// executeSession runs the answer loop over ordered. If existingSessionID is 0,
// a new sessions row is created lazily on the first submitted answer, as
// before; otherwise the caller is resuming an already-started session
// (--continue), so that id is used directly and no new row is created.
// ordered itself is never persisted — see planQuestions/planPool.
func executeSession(ctx context.Context, c *core.Core, pf practiceFlags, ordered []*core.Question, existingSessionID int64) error {
	if pf.showAnswer {
		return runAnswerReveal(c, pf, ordered)
	}

	var timeLimitSec, qTimeLimitSec *int
	if pf.timeLimit > 0 {
		v := int(pf.timeLimit.Seconds())
		timeLimitSec = &v
	}
	if pf.questionTimeLimit > 0 {
		v := int(pf.questionTimeLimit.Seconds())
		qTimeLimitSec = &v
	}

	sessionID := existingSessionID
	sessionStarted := existingSessionID > 0

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt)
	defer signal.Stop(sigCh)

	sessionDeadline := time.Time{}
	if pf.timeLimit > 0 {
		sessionDeadline = time.Now().Add(pf.timeLimit)
	}

	answered, correct, onTime, timedOut := 0, 0, 0, 0
	var totalTimeTakenMs int64
	exitReason := "completed"
	stdin := bufio.NewReader(os.Stdin)

	highlight := !fullExamSimulation(pf)
	if pf.highlight != nil {
		highlight = *pf.highlight
	}

	var lastExternalImage string
	defer killExternalViewer(&lastExternalImage)

questionLoop:
	for i, q := range ordered {
		clock := ""
		if pf.showTime && !sessionDeadline.IsZero() {
			clock = "  " + timeLeft(sessionDeadline)
		}
		fmt.Printf("\nQuestion %d of %d  (%s, q%d, %s)  [%s %s]%s\n",
			i+1, len(ordered), q.ExamID, q.ID, q.Topic(),
			color.New(color.FgGreen, color.Bold).Sprintf("%d✓", correct),
			color.New(color.FgRed, color.Bold).Sprintf("%d✗", answered-correct), clock)
		killExternalViewer(&lastExternalImage)
		if q.Text != nil {
			showTextQuestion(q, highlight)
		} else if err := renderImage(c, q, pf.imageViewer, pf.dark, &lastExternalImage); err != nil {
			fmt.Printf("[image unavailable: %v]\n", err)
		}

		prompt := "Your answer ('q' to quit, '?' if you don't know, '-' to skip, '--' to never ask again): "
		switch {
		case q.Text != nil && q.Text.Program() == "":
			prompt = "Your answer (x report broken, ? don't know, - skip, -- never ask again, q quit): "
		case q.Text != nil:
			prompt = "Your answer (c? preview option c, c! run it, c!! trace it, x report broken, " + highlightToggle + " highlighting, ? don't know, - skip, -- never ask again, q quit): "
		}

		if timed := pf.timeLimit > 0 || pf.questionTimeLimit > 0; timed {
			prompt = strings.Replace(prompt, "'q' to quit", "'t' for time left, 'q' to quit", 1)
			prompt = strings.Replace(prompt, "q quit)", "t time left, q quit)", 1)
		}

		if len(q.SubAnswers) > 1 {
			labels := make([]string, len(q.SubAnswers))
			for i, sa := range q.SubAnswers {
				if sa.BQ != "" {
					labels[i] = fmt.Sprintf("%d%s", sa.SQ, sa.BQ)
				} else {
					labels[i] = fmt.Sprintf("%d", sa.SQ)
				}
			}
			fmt.Printf("This question has %d blanks (%s) — answer as a comma-separated list of letters in that order, e.g. c,b,c,b,a.\n", len(labels), strings.Join(labels, ","))
		}

		var timers []<-chan time.Time
		if pf.questionTimeLimit > 0 {
			timers = append(timers, time.After(pf.questionTimeLimit))
		}
		if !sessionDeadline.IsZero() {
			timers = append(timers, time.After(time.Until(sessionDeadline)))
		}

		start := time.Now()
		questionDeadline := time.Time{}
		if pf.questionTimeLimit > 0 {
			questionDeadline = start.Add(pf.questionTimeLimit)
		}
		lateFired := false
		assisted := false

		var answer string
		var result *core.AnswerResult
		var dontKnow bool
		var elapsed time.Duration
	answerLoop:
		for {
			answerCh := make(chan string, 1)
			go func() {
				for {
					fmt.Print(prompt)
					line, _ := stdin.ReadString('\n')
					a := strings.TrimSpace(line)
					if a == "" {
						continue
					}
					answerCh <- a
					return
				}
			}()

		waitLoop:
			for {
				var timerCh <-chan time.Time
				if len(timers) > 0 {
					timerCh = timers[0]
				}
				select {
				case a := <-answerCh:
					answer = a
					break waitLoop
				case <-sigCh:
					exitReason = "interrupted"
					break questionLoop
				case <-timerCh:
					if !lateFired {
						lateFired = true
						fmt.Println("\n[time's up — answer will be recorded as timed out once submitted]")
					}
					timers = timers[1:]
					if len(timers) == 0 {
						// keep waiting on answerCh only
						timerCh = nil
					}
				}
			}

			if strings.EqualFold(answer, "t") {
				var parts []string
				if !sessionDeadline.IsZero() {
					parts = append(parts, "session: "+timeLeft(sessionDeadline))
				}
				if !questionDeadline.IsZero() {
					parts = append(parts, "question: "+timeLeft(questionDeadline))
				}
				if len(parts) == 0 {
					parts = append(parts, "no time limit")
				}
				fmt.Println(strings.Join(parts, " · "))
				continue answerLoop
			}

			if q.Text != nil && textCommand(q, answer, &highlight, !fullExamSimulation(pf), &assisted) {
				continue answerLoop
			}
			if q.Text != nil && strings.EqualFold(answer, "x") {
				fmt.Print("What is wrong with this question? ")
				reason, _ := stdin.ReadString('\n')
				if err := c.ReportQuestion(ctx, q.GlobalID(), reason); err != nil {
					fmt.Printf("error reporting question: %v\n", err)
					continue answerLoop
				}
				fmt.Println("Reported. It won't be asked again and stays out of the generated stats.")
				continue questionLoop
			}

			if strings.EqualFold(answer, "q") {
				exitReason = "interrupted"
				break questionLoop
			}

			if answer == "-" {
				continue questionLoop
			}

			if answer == "--" {
				if err := c.IgnoreQuestion(ctx, q.GlobalID()); err != nil {
					fmt.Printf("error ignoring question: %v\n", err)
					continue answerLoop
				}
				fmt.Println("Ignored. It won't be asked again.")
				continue questionLoop
			}

			dontKnow = answer == "?" || strings.EqualFold(answer, "idk")
			if dontKnow {
				// Recorded as its own sentinel answer so it's distinguishable from a
				// wrong guess in the attempts log, but still grades as incorrect and
				// still counts as an answered question (the user did respond).
				answer = "idk"
			}
			if q.Text != nil && !validTextAnswer(q, answer) {
				fmt.Printf("%q is not an option of this question.\n", answer)
				continue answerLoop
			}

			if !sessionStarted {
				id, err := c.StartSession(ctx, core.SessionParams{
					ExamType:                 pf.examType,
					ExamID:                   pf.examID,
					Topic:                    pf.topic,
					Tags:                     pf.tags,
					Part:                     pf.part,
					Mode:                     sessionMode(pf),
					OrderStrategy:            pf.order,
					QuestionLimit:            pf.limit,
					QuestionNumber:           pf.question,
					TimeLimitSeconds:         timeLimitSec,
					QuestionTimeLimitSeconds: qTimeLimitSec,
					Unanswered:               pf.unanswered,
					Source:                   pf.source,
				})
				if err != nil {
					fmt.Printf("error starting session: %v\n", err)
					continue questionLoop
				}
				sessionID = id
				sessionStarted = true
			}

			elapsed = time.Since(start)
			var err error
			result, err = c.SubmitAnswerAssisted(ctx, sessionID, q.GlobalID(), answer, lateFired, int(elapsed.Milliseconds()), assisted)
			if err != nil {
				if errors.Is(err, core.ErrInvalidAnswer) {
					fmt.Printf("%v\n", err)
					continue answerLoop
				}
				fmt.Printf("error submitting answer: %v\n", err)
				continue questionLoop
			}
			break answerLoop
		}

		answered++
		totalTimeTakenMs += elapsed.Milliseconds()
		switch {
		case result.Correct:
			correct++
			color.New(color.FgGreen, color.Bold).Println("✓ Correct!")
		case dontKnow:
			color.New(color.FgYellow, color.Bold).Printf("○ Marked as unknown. Correct answer: %s\n", result.CorrectAnswer)
		case result.Score > 0:
			color.New(color.FgYellow, color.Bold).Printf("△ Partial credit (%.0f%%). Correct answer: %s\n", result.Score*100, result.CorrectAnswer)
		default:
			color.New(color.FgRed, color.Bold).Printf("✗ Incorrect. Correct answer: %s\n", result.CorrectAnswer)
		}
		printTags(q)
		if q.Text != nil {
			printOptionReport(q)
		}
		if lateFired {
			timedOut++
		} else {
			onTime++
		}

		if pf.explanations && result.Explanation != nil {
			readStart := time.Now()
			fmt.Println()
			rendered, err := glamour.Render(result.Explanation.Explanation, "dark")
			if err != nil {
				fmt.Println(result.Explanation.Explanation)
			} else {
				fmt.Println(rendered)
			}
			fmt.Print("Press Enter to continue...")
			stdin.ReadString('\n')
			// The session time limit measures time spent on questions, so push the
			// deadline out by however long the explanation was on screen.
			if !sessionDeadline.IsZero() {
				sessionDeadline = sessionDeadline.Add(time.Since(readStart))
			}
		}
	}

	if sessionStarted {
		if err := c.EndSession(ctx, sessionID, exitReason); err != nil {
			return err
		}
	}

	fmt.Println()
	examLabel := pf.examID
	if examLabel == "" {
		examLabel = pf.examType
	}
	fmt.Printf("Session: %s · %s mode\n", examLabel, sessionMode(pf))
	fmt.Printf("Answered: %d / %d planned\n", answered, len(ordered))
	if answered > 0 {
		fmt.Printf("Correct:  %d (%.0f%%)\n", correct, float64(correct)/float64(answered)*100)
	} else {
		fmt.Printf("Correct:  0 (0%%)\n")
	}
	fmt.Printf("On time:  %d · Timed out: %d\n", onTime, timedOut)
	if answered > 0 {
		fmt.Printf("Avg time per question: %.1fs\n", float64(totalTimeTakenMs)/float64(answered)/1000)
	} else {
		fmt.Printf("Avg time per question: n/a\n")
	}
	if answered > 0 {
		fmt.Printf("Duration: %s\n", formatDuration(time.Duration(totalTimeTakenMs)*time.Millisecond))
	}
	fmt.Printf("Exit: %s\n", exitReason)

	return nil
}

// timeLeft describes the time until deadline as a clock, h:mm:ss or m:ss.
func timeLeft(deadline time.Time) string {
	return clockLeft(time.Until(deadline))
}

func clockLeft(d time.Duration) string {
	if d <= 0 {
		return "time's up"
	}
	s := int(d.Round(time.Second).Seconds())
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d left", s/3600, s/60%60, s%60)
	}
	return fmt.Sprintf("%d:%02d left", s/60, s%60)
}

// runAnswerReveal walks ordered, showing each question's image immediately
// followed by its correct answer and explanation — a read-only reference
// mode. The user just presses Enter to advance ('q' to quit early); nothing
// is graded and no session/attempt rows are written to the progress DB.
func runAnswerReveal(c *core.Core, pf practiceFlags, ordered []*core.Question) error {
	stdin := bufio.NewReader(os.Stdin)
	var lastExternalImage string
	defer killExternalViewer(&lastExternalImage)

	for i, q := range ordered {
		fmt.Printf("\nQuestion %d of %d  (%s, q%d, %s)\n", i+1, len(ordered), q.ExamID, q.ID, q.Topic())
		killExternalViewer(&lastExternalImage)
		if q.Text != nil {
			showTextQuestion(q, pf.highlight == nil || *pf.highlight)
		} else if err := renderImage(c, q, pf.imageViewer, pf.dark, &lastExternalImage); err != nil {
			fmt.Printf("[image unavailable: %v]\n", err)
		}

		fmt.Printf("Correct answer: %s\n", core.AnswerLabel(q))
		printTags(q)
		if q.Text != nil {
			printOptionReport(q)
		}
		if q.Explanation != nil {
			fmt.Println()
			rendered, err := glamour.Render(q.Explanation.Explanation, "dark")
			if err != nil {
				fmt.Println(q.Explanation.Explanation)
			} else {
				fmt.Println(rendered)
			}
		}

		fmt.Print("\nPress Enter to continue ('q' to quit): ")
		line, _ := stdin.ReadString('\n')
		if strings.EqualFold(strings.TrimSpace(line), "q") {
			break
		}
	}
	return nil
}
