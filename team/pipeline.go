// Package team implements a simple Master → Summary → Writer multi-agent pipeline on top of model.ChatModel.
package team

import (
	"context"
	"fmt"
	"strings"

	"github.com/aa-nadim/go-agent-sdk/message"
	"github.com/aa-nadim/go-agent-sdk/model"
)

// Agent is one role in the pipeline (system prompt + label).
type Agent struct {
	Name   string
	System string
}

// Pipeline runs three sequential Generate calls: Master plans, Summary compresses context, Writer produces the artifact.
type Pipeline struct {
	Model       model.ChatModel
	BaseOptions model.Options

	Master  Agent
	Summary Agent
	Writer  Agent
}

// Input carries user goal, optional long text to summarize, and writer-side constraints (tone, format, length).
type Input struct {
	UserGoal          string
	LongContext       string
	WriterConstraints string
}

// Output holds the three stage outputs.
type Output struct {
	Plan    string
	Summary string
	Final   string
}

// Run executes Master → Summary → Writer using the same ChatModel and BaseOptions (model name, temperature, etc.).
func (p *Pipeline) Run(ctx context.Context, in Input) (Output, error) {
	if p == nil || p.Model == nil {
		return Output{}, fmt.Errorf("team: nil pipeline or model")
	}
	if strings.TrimSpace(in.UserGoal) == "" {
		return Output{}, fmt.Errorf("team: empty UserGoal")
	}

	opts := p.BaseOptions
	var out Output

	msgs := []message.Message{
		{Role: message.RoleSystem, Content: p.Master.System},
		{Role: message.RoleUser, Content: in.UserGoal},
	}
	r1, err := p.Model.Generate(ctx, msgs, opts)
	if err != nil {
		return Output{}, fmt.Errorf("team master: %w", err)
	}
	out.Plan = strings.TrimSpace(r1.Text)

	summaryUser := buildSummaryUserMessage(out.Plan, in.LongContext)
	msgs = []message.Message{
		{Role: message.RoleSystem, Content: p.Summary.System},
		{Role: message.RoleUser, Content: summaryUser},
	}
	r2, err := p.Model.Generate(ctx, msgs, opts)
	if err != nil {
		return Output{}, fmt.Errorf("team summary: %w", err)
	}
	out.Summary = strings.TrimSpace(r2.Text)

	writerUser := buildWriterUserMessage(out.Summary, in.WriterConstraints)
	msgs = []message.Message{
		{Role: message.RoleSystem, Content: p.Writer.System},
		{Role: message.RoleUser, Content: writerUser},
	}
	r3, err := p.Model.Generate(ctx, msgs, opts)
	if err != nil {
		return Output{}, fmt.Errorf("team writer: %w", err)
	}
	out.Final = strings.TrimSpace(r3.Text)

	return out, nil
}

func buildSummaryUserMessage(plan, longContext string) string {
	var b strings.Builder
	b.WriteString("Here is the Master agent plan (for alignment):\n\n")
	b.WriteString(plan)
	b.WriteString("\n\n")
	if strings.TrimSpace(longContext) != "" {
		b.WriteString("Summarize the following text for the Writer. Preserve facts; be concise.\n\n")
		b.WriteString(longContext)
	} else {
		b.WriteString("No separate long context was provided. Produce a short bullet outline of the plan that the Writer can use.")
	}
	return b.String()
}

func buildWriterUserMessage(summary, constraints string) string {
	var b strings.Builder
	b.WriteString("Use this summary as the main substance:\n\n")
	b.WriteString(summary)
	b.WriteString("\n\n")
	b.WriteString("Constraints / style:\n")
	if strings.TrimSpace(constraints) != "" {
		b.WriteString(constraints)
	} else {
		b.WriteString("(none specified — use clear structure and a neutral professional tone.)")
	}
	b.WriteString("\n\nProduce the final artifact only, without meta-commentary.")
	return b.String()
}

// DefaultAgents returns sensible English system prompts for the three roles.
func DefaultAgents() (master, summary, writer Agent) {
	master = Agent{
		Name: "Master",
		System: `You are the Master agent. Given the user's goal, produce a short actionable plan: objective, key steps, and what the Writer should deliver. ` +
			`Use bullet points. Do not call external tools; stay under ~200 words.`,
	}
	summary = Agent{
		Name: "Summary",
		System: `You are the Summary agent. Compress and clarify content for the Writer. ` +
			`Remove fluff; keep structure (bullets OK). If no long text is provided, summarize the Master plan instead.`,
	}
	writer = Agent{
		Name: "Writer",
		System: `You are the Writer agent. Turn the summary + constraints into the final deliverable (article, email, spec section, etc.). ` +
			`Follow constraints strictly. Do not mention Master/Summary agents.`,
	}
	return master, summary, writer
}

// NewDefaultPipeline builds a Pipeline with DefaultAgents and the given model/options.
func NewDefaultPipeline(m model.ChatModel, opts model.Options) *Pipeline {
	mm, sm, wr := DefaultAgents()
	return &Pipeline{
		Model:       m,
		BaseOptions: opts,
		Master:      mm,
		Summary:     sm,
		Writer:      wr,
	}
}
