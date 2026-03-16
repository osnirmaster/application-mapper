package mapper

type Detector interface {
	Detect(rootPath string, profile *ApplicationProfile)
}
