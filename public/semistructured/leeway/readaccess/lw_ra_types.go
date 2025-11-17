package readaccess

import (
	"strings"

	"github.com/h423l-dev/boxer/public/semistructured/leeway/common"
	"github.com/h423l-dev/boxer/public/semistructured/leeway/ddl/golang"
)

type GoClassBuilder struct {
	builder    *strings.Builder
	tech       *golang.TechnologySpecificCodeGenerator
	fatRuntime bool
}
type GeneratorDriver struct {
	builder          *GoClassBuilder
	validator        *common.TableValidator
	namingConvention common.NamingConventionI
	tech             common.TechnologySpecificGeneratorI
	fatRuntime       bool
}
