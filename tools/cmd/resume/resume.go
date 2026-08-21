// Command resume validates data/resume.yaml and exports it as JSON Resume.
//
//	resume validate   # check the data file, non-zero exit on problems
//	resume export     # write JSON Resume to stdout
//
// The data file is found by walking up from the working directory, so the
// command works from anywhere inside the repo.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	yaml "go.yaml.in/yaml/v3"
)

const (
	jsonResumeSchema = "https://raw.githubusercontent.com/jsonresume/resume-schema/v1.0.0/schema.json"
	defaultDataPath  = "data/resume.yaml"
)

// Field names follow the JSON Resume schema so the export is portable.
type Resume struct {
	Basics       Basics        `yaml:"basics"       json:"basics"`
	Work         []Work        `yaml:"work"         json:"work,omitempty"`
	Projects     []Project     `yaml:"projects"     json:"projects,omitempty"`
	Education    []Education   `yaml:"education"    json:"education,omitempty"`
	Skills       []Skill       `yaml:"skills"       json:"skills,omitempty"`
	Certificates []Certificate `yaml:"certificates" json:"certificates,omitempty"`
	Awards       []Award       `yaml:"awards"       json:"awards,omitempty"`
	Languages    []Language    `yaml:"languages"    json:"languages,omitempty"`
	Meta         *Meta         `yaml:"-"            json:"meta,omitempty"`
	Schema       string        `yaml:"-"            json:"$schema,omitempty"`
}

type Basics struct {
	Name     string    `yaml:"name"     json:"name"`
	Label    string    `yaml:"label"    json:"label,omitempty"`
	Email    string    `yaml:"email"    json:"email,omitempty"`
	Phone    string    `yaml:"phone"    json:"phone,omitempty"`
	URL      string    `yaml:"url"      json:"url,omitempty"`
	Summary  string    `yaml:"summary"  json:"summary,omitempty"`
	Location *Location `yaml:"location" json:"location,omitempty"`
	Profiles []Profile `yaml:"profiles" json:"profiles,omitempty"`
}

type Location struct {
	City        string `yaml:"city"        json:"city,omitempty"`
	Region      string `yaml:"region"      json:"region,omitempty"`
	CountryCode string `yaml:"countryCode" json:"countryCode,omitempty"`
	PostalCode  string `yaml:"postalCode"  json:"postalCode,omitempty"`
	Address     string `yaml:"address"     json:"address,omitempty"`
}

type Profile struct {
	Network  string `yaml:"network"  json:"network,omitempty"`
	Username string `yaml:"username" json:"username,omitempty"`
	URL      string `yaml:"url"      json:"url,omitempty"`
}

type Work struct {
	Name       string   `yaml:"name"       json:"name"`
	Position   string   `yaml:"position"   json:"position"`
	URL        string   `yaml:"url"        json:"url,omitempty"`
	Location   string   `yaml:"location"   json:"location,omitempty"`
	StartDate  string   `yaml:"startDate"  json:"startDate,omitempty"`
	EndDate    string   `yaml:"endDate"    json:"endDate,omitempty"`
	Summary    string   `yaml:"summary"    json:"summary,omitempty"`
	Highlights []string `yaml:"highlights" json:"highlights,omitempty"`
}

type Project struct {
	Name        string   `yaml:"name"        json:"name"`
	Description string   `yaml:"description" json:"description,omitempty"`
	URL         string   `yaml:"url"         json:"url,omitempty"`
	StartDate   string   `yaml:"startDate"   json:"startDate,omitempty"`
	EndDate     string   `yaml:"endDate"     json:"endDate,omitempty"`
	Highlights  []string `yaml:"highlights"  json:"highlights,omitempty"`
	Keywords    []string `yaml:"keywords"    json:"keywords,omitempty"`
}

type Education struct {
	Institution string   `yaml:"institution" json:"institution"`
	URL         string   `yaml:"url"         json:"url,omitempty"`
	Area        string   `yaml:"area"        json:"area,omitempty"`
	StudyType   string   `yaml:"studyType"   json:"studyType,omitempty"`
	Location    string   `yaml:"location"    json:"location,omitempty"`
	StartDate   string   `yaml:"startDate"   json:"startDate,omitempty"`
	EndDate     string   `yaml:"endDate"     json:"endDate,omitempty"`
	Score       string   `yaml:"score"       json:"score,omitempty"`
	Courses     []string `yaml:"courses"     json:"courses,omitempty"`
}

type Skill struct {
	Name     string   `yaml:"name"     json:"name"`
	Level    string   `yaml:"level"    json:"level,omitempty"`
	Keywords []string `yaml:"keywords" json:"keywords,omitempty"`
}

type Certificate struct {
	Name   string `yaml:"name"   json:"name"`
	Date   string `yaml:"date"   json:"date,omitempty"`
	Issuer string `yaml:"issuer" json:"issuer,omitempty"`
	URL    string `yaml:"url"    json:"url,omitempty"`
}

type Award struct {
	Title   string `yaml:"title"   json:"title"`
	Date    string `yaml:"date"    json:"date,omitempty"`
	Awarder string `yaml:"awarder" json:"awarder,omitempty"`
	Summary string `yaml:"summary" json:"summary,omitempty"`
}

type Language struct {
	Language string `yaml:"language" json:"language"`
	Fluency  string `yaml:"fluency"  json:"fluency,omitempty"`
}

type Meta struct {
	Canonical    string `json:"canonical,omitempty"`
	LastModified string `json:"lastModified,omitempty"`
}

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		var v *validationError
		if errors.As(err, &v) {
			fmt.Fprint(os.Stderr, v.Error())
			os.Exit(1)
		}
		fmt.Fprintf(os.Stderr, "resume: %v\n", err)
		os.Exit(2)
	}
}

func usage(w io.Writer) {
	fmt.Fprint(w, `usage: resume <command> [flags]

Commands:
  validate   check data/resume.yaml for missing fields and malformed dates
  export     write the resume to stdout as JSON Resume

Flags:
  -data path   path to the resume YAML (default: found by walking up from the
               working directory to `+defaultDataPath+`)
  -o path      write output to a file instead of stdout (export only)
`)
}

func run(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		usage(stderr)
		return errors.New("no command given")
	}

	cmd, rest := args[0], args[1:]

	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(stderr)
	dataPath := fs.String("data", "", "path to the resume YAML file")
	outPath := fs.String("o", "", "write output to this file instead of stdout")
	if err := fs.Parse(rest); err != nil {
		return err
	}

	switch cmd {
	case "validate", "export":
	case "help", "-h", "--help":
		usage(stdout)
		return nil
	default:
		usage(stderr)
		return fmt.Errorf("unknown command %q", cmd)
	}

	path, err := resolveDataPath(*dataPath)
	if err != nil {
		return err
	}

	resume, err := load(path)
	if err != nil {
		return err
	}

	if problems := validate(resume); len(problems) > 0 {
		return &validationError{path: path, problems: problems}
	}

	if cmd == "validate" {
		fmt.Fprintf(stderr, "ok: %s is valid\n", path)
		return nil
	}

	return export(resume, path, *outPath, stdout)
}

// resolveDataPath returns an explicit path unchanged, or walks up from the
// working directory looking for data/resume.yaml.
func resolveDataPath(explicit string) (string, error) {
	if explicit != "" {
		return explicit, nil
	}

	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	for {
		candidate := filepath.Join(dir, filepath.FromSlash(defaultDataPath))
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("could not find %s in %q or any parent directory (use -data)", defaultDataPath, mustGetwd())
		}
		dir = parent
	}
}

func mustGetwd() string {
	wd, err := os.Getwd()
	if err != nil {
		return "."
	}
	return wd
}

func load(path string) (*Resume, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	dec := yaml.NewDecoder(f)
	dec.KnownFields(true) // catch typo'd keys instead of silently dropping them

	var r Resume
	if err := dec.Decode(&r); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", path, err)
	}
	return &r, nil
}

type problem struct {
	field string
	msg   string
}

type validationError struct {
	path     string
	problems []problem
}

func (e *validationError) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s: %d problem(s)\n", e.path, len(e.problems))
	for _, p := range e.problems {
		fmt.Fprintf(&b, "  %-28s %s\n", p.field, p.msg)
	}
	return b.String()
}

var (
	dateRE  = regexp.MustCompile(`^\d{4}(-\d{2}(-\d{2})?)?$`)
	emailRE = regexp.MustCompile(`^[^@\s]+@[^@\s.]+\.[^@\s]+$`)
)

func validate(r *Resume) []problem {
	var ps []problem
	add := func(field, msg string) { ps = append(ps, problem{field, msg}) }

	if strings.TrimSpace(r.Basics.Name) == "" {
		add("basics.name", "is required")
	}
	if strings.TrimSpace(r.Basics.Label) == "" {
		add("basics.label", "is required")
	}
	if e := r.Basics.Email; e != "" && !emailRE.MatchString(e) {
		add("basics.email", fmt.Sprintf("%q is not a valid email address", e))
	}
	for i, p := range r.Basics.Profiles {
		f := fmt.Sprintf("basics.profiles[%d]", i)
		if p.Network == "" && p.Username == "" {
			add(f, "needs a network or username to label the link")
		}
		checkURL(add, f+".url", p.URL)
	}

	for i, w := range r.Work {
		f := fmt.Sprintf("work[%d]", i)
		require(add, f+".name", w.Name)
		require(add, f+".position", w.Position)
		require(add, f+".startDate", w.StartDate)
		checkRange(add, f, w.StartDate, w.EndDate)
		checkURL(add, f+".url", w.URL)
		if len(w.Highlights) == 0 && w.Summary == "" {
			add(f, "has neither a summary nor highlights")
		}
	}

	for i, p := range r.Projects {
		f := fmt.Sprintf("projects[%d]", i)
		require(add, f+".name", p.Name)
		checkRange(add, f, p.StartDate, p.EndDate)
		checkURL(add, f+".url", p.URL)
	}

	for i, e := range r.Education {
		f := fmt.Sprintf("education[%d]", i)
		require(add, f+".institution", e.Institution)
		checkRange(add, f, e.StartDate, e.EndDate)
		checkURL(add, f+".url", e.URL)
	}

	for i, s := range r.Skills {
		f := fmt.Sprintf("skills[%d]", i)
		require(add, f+".name", s.Name)
		if len(s.Keywords) == 0 {
			add(f+".keywords", "is empty")
		}
	}

	for i, c := range r.Certificates {
		f := fmt.Sprintf("certificates[%d]", i)
		require(add, f+".name", c.Name)
		checkDate(add, f+".date", c.Date)
		checkURL(add, f+".url", c.URL)
	}

	for i, a := range r.Awards {
		f := fmt.Sprintf("awards[%d]", i)
		require(add, f+".title", a.Title)
		checkDate(add, f+".date", a.Date)
	}

	for i, l := range r.Languages {
		require(add, fmt.Sprintf("languages[%d].language", i), l.Language)
	}

	return ps
}

func require(add func(string, string), field, value string) {
	if strings.TrimSpace(value) == "" {
		add(field, "is required")
	}
}

func checkURL(add func(string, string), field, value string) {
	if value == "" {
		return
	}
	if !strings.HasPrefix(value, "http://") && !strings.HasPrefix(value, "https://") {
		add(field, fmt.Sprintf("%q should start with http:// or https://", value))
	}
}

func checkDate(add func(string, string), field, value string) {
	if value == "" {
		return
	}
	if _, err := parseDate(value); err != nil {
		add(field, err.Error())
	}
}

func checkRange(add func(string, string), prefix, start, end string) {
	checkDate(add, prefix+".startDate", start)
	checkDate(add, prefix+".endDate", end)

	if start == "" || end == "" {
		return
	}
	s, errS := parseDate(start)
	e, errE := parseDate(end)
	if errS != nil || errE != nil {
		return
	}
	if e.Before(s) {
		add(prefix+".endDate", fmt.Sprintf("%q is before startDate %q", end, start))
	}
}

// parseDate accepts YYYY, YYYY-MM, or YYYY-MM-DD and returns the first instant
// of that period.
func parseDate(s string) (time.Time, error) {
	if !dateRE.MatchString(s) {
		return time.Time{}, fmt.Errorf("%q is not YYYY, YYYY-MM, or YYYY-MM-DD", s)
	}

	layout := "2006-01-02"
	switch len(s) {
	case 4:
		layout = "2006"
	case 7:
		layout = "2006-01"
	}

	t, err := time.Parse(layout, s)
	if err != nil {
		return time.Time{}, fmt.Errorf("%q is not a real date", s)
	}
	return t, nil
}

func export(r *Resume, dataPath, outPath string, stdout io.Writer) error {
	r.Schema = jsonResumeSchema
	meta := &Meta{Canonical: r.Basics.URL}
	if fi, err := os.Stat(dataPath); err == nil {
		meta.LastModified = fi.ModTime().UTC().Format(time.RFC3339)
	}
	r.Meta = meta

	w := stdout
	if outPath != "" {
		f, err := os.Create(outPath)
		if err != nil {
			return err
		}
		defer f.Close()
		w = f
	}

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(r)
}
