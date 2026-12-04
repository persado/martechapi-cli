package cli

import (
	"fmt"
	"strings"

	"github.com/persado/martechapi-cli/src/pkg/api"
	"github.com/spf13/cobra"
)

func newOptimizeCmd(g *globalFlags) *cobra.Command {
	var (
		acc                accountFlags
		w                  waitFlags
		variant, context   string
		assistantID, file  string
		alwaysUse          []string
		charLimit          map[string]int
		seeding, edit, pii bool
	)
	cmd := &cobra.Command{
		Use:   "optimize",
		Short: "Generate scored, ranked alternatives for one variant (POST /v1/optimize)",
		Long: fmt.Sprintf(`Score one variant of marketing copy, generate alternatives for it and return them
scored and ranked.

Give the variant with --variant: plain text for the channel's text touchpoint,
or a JSON object of touchpoints for multi-part channels, such as
'{"headline":"...","body":"..."}'. Guide generation with --context, --always-use
(up to %d terms every alternative must contain) and --char-limit.
--pii-check refuses copy or context that holds personal data.

Start from a JSON request with --file, or fill the request in the built-in
editor with --edit. Flags override the file.

The run is a job and can take minutes. By default the command waits for it and
prints the alternatives; --async prints the job id at once (read it later with
"persadomapicli job").`, api.MaxAlwaysUse),
		Example: `  persadomapicli optimize -a "Acme Bank" --variant "Your card is waiting" --context "0% intro APR for 15 months"
  persadomapicli optimize -a "Acme Bank" -c PUSH_NOTIFICATION --variant '{"headline":"Hi","body":"Apply today"}' --char-limit headline=35,body=100
  persadomapicli optimize -a "Acme Bank" --variant "Hello" --always-use "0% intro APR" --async
  persadomapicli optimize --edit`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			req := &api.OptimizeRequest{}
			if file != "" {
				if err := loadFile(cmd, file, req); err != nil {
					return err
				}
			}
			acc.apply(cmd, &req.Channel, &req.DisplayChannel, &req.Account)
			applyPII(cmd, &req.PIICheck, pii)
			f := cmd.Flags()
			if f.Changed("variant") {
				t, err := parseVariant(variant)
				if err != nil {
					return err
				}
				req.Variant = t
			}
			if f.Changed("context") {
				req.Context = context
			}
			if f.Changed("always-use") {
				req.AlwaysUse = alwaysUse
			}
			if f.Changed("char-limit") {
				req.CharacterLimits = mergeLimits(req.CharacterLimits, charLimit)
			}
			if f.Changed("assistant-id") || f.Changed("content-seeding") {
				if req.Generation == nil {
					req.Generation = &api.Generation{}
				}
				if f.Changed("assistant-id") {
					req.Generation.AssistantID = assistantID
				}
				if f.Changed("content-seeding") {
					req.Generation.ContentSeedingEnabled = &seeding
				}
			}
			if err := finalize(cmd, edit, "Optimize request (POST /v1/optimize)", req, optimizeTemplate); err != nil {
				return err
			}
			c, err := g.client()
			if err != nil {
				return err
			}
			return runJob(cmd, g, w, c, func(wait int) (*api.Response[api.Job], error) {
				return c.Optimize(cmd.Context(), req, wait)
			})
		},
	}
	acc.register(cmd)
	w.register(cmd, true)
	piiFlag(cmd, &pii)
	f := cmd.Flags()
	f.StringVarP(&variant, "variant", "v", "", "the variant to optimize: plain text, or a JSON object of touchpoints")
	f.StringVar(&context, "context", "", fmt.Sprintf("background that guides generation (up to %d characters, no personal data)", api.MaxContextLength))
	f.StringArrayVar(&alwaysUse, "always-use", nil, fmt.Sprintf("a term every alternative must contain (repeat for up to %d)", api.MaxAlwaysUse))
	f.StringToIntVar(&charLimit, "char-limit", nil, "maximum length per touchpoint, KEY=N (repeat, or comma-separated)")
	f.StringVar(&assistantID, "assistant-id", "", "generation assistant id")
	f.BoolVar(&seeding, "content-seeding", false, "enable content seeding (--content-seeding=false disables it); sends the generation object")
	f.StringVarP(&file, "file", "f", "", "read the JSON request from this file (- for stdin)")
	f.BoolVarP(&edit, "edit", "e", false, "fill the request in the built-in editor, starting from the flags given")
	return apiCommand(cmd)
}

// mergeLimits adds the flag limits to dst, with lower-cased keys as the API expects.
func mergeLimits(dst, flag map[string]int) map[string]int {
	if dst == nil {
		dst = map[string]int{}
	}
	for k, v := range flag {
		dst[strings.ToLower(strings.TrimSpace(k))] = v
	}
	return dst
}

func optimizeTemplate(r *api.OptimizeRequest) string {
	variant := r.Variant
	if len(variant) == 0 {
		variant = api.Touchpoints{"text": ""}
	}
	alwaysUse := r.AlwaysUse
	if alwaysUse == nil {
		alwaysUse = []string{}
	}
	help := append([]string{
		"Optimize one variant: the API scores it, generates alternatives and returns them scored and ranked.",
		"variant maps touchpoint keys to copy and is required, for example {\"text\": \"...\"}.",
		fmt.Sprintf("context: background that guides generation (up to %d characters, no personal data).", api.MaxContextLength),
		fmt.Sprintf("alwaysUse: up to %d terms (1 to %d characters each) every alternative must contain.", api.MaxAlwaysUse, api.MaxAlwaysUseLength),
		"characterLimits: maximum length per touchpoint, such as {\"headline\": 35}.",
		piiHelp,
		"generation is null unless set. When set it is {\"assistantId\": \"...\", \"contentSeedingEnabled\": true} and contentSeedingEnabled is required.",
	}, accountHelp()...)
	return template(help, object{
		{"piiCheck", r.PIICheck},
		{"channel", orDefault(r.Channel, api.DefaultChannel)},
		{"displayChannel", r.DisplayChannel},
		{"account", accountTemplate(r.Account)},
		{"variant", variant},
		{"context", r.Context},
		{"alwaysUse", alwaysUse},
		{"characterLimits", orEmpty(r.CharacterLimits)},
		{"generation", r.Generation},
	})
}

func orEmpty(m map[string]int) map[string]int {
	if m == nil {
		return map[string]int{}
	}
	return m
}
