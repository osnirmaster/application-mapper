package mapper

type Evidence struct {
	Category string `json:"category"`
	Source   string `json:"source"`
	Detail   string `json:"detail"`
}

type DetectedPattern struct {
	Name       string `json:"name"`
	Confidence string `json:"confidence"`
	Rationale  string `json:"rationale"`
}

type ResourceProfile struct {
	CPURequests    []string `json:"cpu_requests"`
	CPULimits      []string `json:"cpu_limits"`
	MemoryRequests []string `json:"memory_requests"`
	MemoryLimits   []string `json:"memory_limits"`
}

type ApplicationProfile struct {
	ApplicationName     string              `json:"application_name"`
	RootPath            string              `json:"root_path"`
	Languages           []string            `json:"languages"`
	Frameworks          []string            `json:"frameworks"`
	BuildTools          []string            `json:"build_tools"`
	Databases           []string            `json:"databases"`
	Messaging           []string            `json:"messaging"`
	CloudProviders      []string            `json:"cloud_providers"`
	Integrations        []string            `json:"integrations"`
	RuntimeArtifacts    []string            `json:"runtime_artifacts"`
	DeploymentArtifacts []string            `json:"deployment_artifacts"`
	Dependencies        []string            `json:"dependencies"`
	Patterns            []DetectedPattern   `json:"patterns"`
	Resources           ResourceProfile     `json:"resources"`
	Evidence            []Evidence          `json:"evidence"`
	Metadata            map[string][]string `json:"metadata"`
}

func NewApplicationProfile(name, rootPath string) ApplicationProfile {
	return ApplicationProfile{
		ApplicationName:     name,
		RootPath:            rootPath,
		Languages:           []string{},
		Frameworks:          []string{},
		BuildTools:          []string{},
		Databases:           []string{},
		Messaging:           []string{},
		CloudProviders:      []string{},
		Integrations:        []string{},
		RuntimeArtifacts:    []string{},
		DeploymentArtifacts: []string{},
		Dependencies:        []string{},
		Patterns:            []DetectedPattern{},
		Evidence:            []Evidence{},
		Metadata:            map[string][]string{},
		Resources: ResourceProfile{
			CPURequests:    []string{},
			CPULimits:      []string{},
			MemoryRequests: []string{},
			MemoryLimits:   []string{},
		},
	}
}

func addUnique(items *[]string, value string) {
	if value == "" {
		return
	}
	for _, item := range *items {
		if item == value {
			return
		}
	}
	*items = append(*items, value)
}

func addUniqueMetadata(profile *ApplicationProfile, key, value string) {
	if value == "" {
		return
	}
	if profile.Metadata == nil {
		profile.Metadata = map[string][]string{}
	}
	items := profile.Metadata[key]
	for _, item := range items {
		if item == value {
			return
		}
	}
	profile.Metadata[key] = append(profile.Metadata[key], value)
}

func (p *ApplicationProfile) AddEvidence(category, source, detail string) {
	p.Evidence = append(p.Evidence, Evidence{
		Category: category,
		Source:   source,
		Detail:   detail,
	})
}

func (p *ApplicationProfile) AddPattern(name, confidence, rationale string) {
	for _, pattern := range p.Patterns {
		if pattern.Name == name {
			return
		}
	}
	p.Patterns = append(p.Patterns, DetectedPattern{
		Name:       name,
		Confidence: confidence,
		Rationale:  rationale,
	})
}

type ApplicationEdge struct {
	Source   string `json:"source"`
	Target   string `json:"target"`
	Relation string `json:"relation"`
	Evidence string `json:"evidence"`
}

type PortfolioReport struct {
	RootPath     string               `json:"root_path"`
	Applications []ApplicationProfile `json:"applications"`
	Edges        []ApplicationEdge    `json:"edges"`
}

type PatternMatch struct {
	Name       string
	Confidence string
	Rationale  string
}

type GraphNode struct {
	ID         string            `json:"id"`
	Label      string            `json:"label"`
	Type       string            `json:"type"`
	Properties map[string]string `json:"properties,omitempty"`
}

type GraphEdge struct {
	Source     string            `json:"source"`
	Target     string            `json:"target"`
	Type       string            `json:"type"`
	Properties map[string]string `json:"properties,omitempty"`
}

type ArchitectureGraph struct {
	Nodes []GraphNode `json:"nodes"`
	Edges []GraphEdge `json:"edges"`
}
