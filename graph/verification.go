package graph

import (
	"strconv"
	"strings"

	"github.com/gateway-fm/midenscan-backend/internal/models"
)

func accountVerifiedComponentsModelToGraphQL(components []*models.AccountVerifiedComponent) []*AccountVerifiedComponent {
	if len(components) == 0 {
		return nil
	}

	result := make([]*AccountVerifiedComponent, 0, len(components))
	for _, component := range components {
		result = append(result, &AccountVerifiedComponent{
			ID:               component.ID,
			Name:             component.Name,
			ProcedureDigests: component.ProcedureDigests,
			Timestamp:        strconv.FormatInt(component.Timestamp, 10),
			IsCustom:         component.IsCustom,
			PackageID:        component.PackageID,
			PackageType:      component.PackageType,
			PackageDigest:    optionalDigestString(component.PackageDigest),
			Source:           component.Source,
		})
	}
	return result
}

func unknownAccountVerification() *AccountVerification {
	return &AccountVerification{
		Status:     VerificationStatusUnknown,
		Components: []string{},
	}
}

// accountVerificationFromComponents summarises how much of an account's code is
// explained by known components: all procedure roots covered means VERIFIED, some means
// PARTIAL, none means UNVERIFIED.
func accountVerificationFromComponents(procedureRoots []string, components []*models.AccountVerifiedComponent) *AccountVerification {
	roots := make(map[string]struct{}, len(procedureRoots))
	for _, root := range procedureRoots {
		normalized := strings.ToLower(strings.TrimSpace(root))
		if normalized != "" {
			roots[normalized] = struct{}{}
		}
	}
	if len(roots) == 0 {
		return unknownAccountVerification()
	}

	covered := make(map[string]struct{}, len(roots))
	names := make([]string, 0, len(components))
	for _, component := range components {
		names = append(names, component.Name)
		for _, digest := range component.ProcedureDigests {
			normalized := strings.ToLower(digest)
			if _, ok := roots[normalized]; ok {
				covered[normalized] = struct{}{}
			}
		}
	}

	status := VerificationStatusUnverified
	switch {
	case len(covered) == len(roots):
		status = VerificationStatusVerified
	case len(covered) > 0:
		status = VerificationStatusPartial
	}

	return &AccountVerification{
		Status:            status,
		CoveredProcedures: len(covered),
		TotalProcedures:   len(roots),
		Components:        names,
	}
}

func noteVerificationFromScript(script *models.NoteVerifiedScript) *NoteVerification {
	if script == nil {
		return &NoteVerification{Status: VerificationStatusUnverified}
	}

	name := script.Name
	isCustom := script.IsCustom
	return &NoteVerification{
		Status:   VerificationStatusVerified,
		Name:     &name,
		IsCustom: &isCustom,
	}
}
