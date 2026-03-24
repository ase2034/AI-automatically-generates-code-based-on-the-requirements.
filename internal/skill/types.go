package skill

type Skill struct {
	Name         string              `yaml:"name" json:"name"`
	Trigger      string              `yaml:"trigger" json:"trigger"`
	Rules        []Rule              `yaml:"rules" json:"rules"`
	OutputFormat []map[string]string `yaml:"output_format" json:"output_format"`
}

type Rule struct {
	ID          string `yaml:"id" json:"id"`
	Severity    string `yaml:"severity" json:"severity"`
	Description string `yaml:"description" json:"description"`
	Value       int    `yaml:"value,omitempty" json:"value,omitempty"`
}
