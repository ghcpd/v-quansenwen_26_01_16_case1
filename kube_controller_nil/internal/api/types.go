package api

// Metadata describes basic identity and labels.
type Metadata struct {
	Name      string
	Namespace string
	Labels    map[string]string
}

// ServiceSpec holds selection rules for a Service.
type ServiceSpec struct {
	Selector map[string]string
}

// Service models a simple Service-like object.
type Service struct {
	Metadata Metadata
	Spec     *ServiceSpec
}

// Key returns the store key for the service.
func (s *Service) Key() string {
	if s == nil {
		return ""
	}
	if s.Metadata.Namespace == "" {
		return s.Metadata.Name
	}
	return s.Metadata.Namespace + "/" + s.Metadata.Name
}
