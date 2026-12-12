package custom_request

import (
	"net/http"

	"github.com/mutannejs/luof-go/pkg/lerror"

	"github.com/Oudwins/zog"
	"github.com/labstack/echo/v4"
)

// Valida os parâmetros enviados na URL com base no schema
// passado em "validation", e atribui os parâmetros à
// variável passada em "values". Retorna erro descritivo
// se a validação ou conversão dos dados falhou
func (cr *CRequest) RequestParamsOperations(
	paramsValue any,
	validation **zog.StructSchema,
) error {
	return cr.RequestOperations(
		RequestValues{ Params: paramsValue },
		RequestValidations{ Params: *validation },
	)
}

// Valida o corpo json enviado na request com base no schema
// passado em "validation", e atribui o corpo da request à
// estrutura passada em "values". Retorna erro descritivo se
// a validação ou conversão dos dados falhou
func (cr *CRequest) RequestJSONOperations(
	jsonValue any,
	validation **zog.StructSchema,
) error {
	return cr.RequestOperations(
		RequestValues{ JsonBody: jsonValue },
		RequestValidations{ JsonBody: *validation },
	)
}

// Valida os campos enviados na request com base nos schemas
// passados em "validations", e atribui os campos da request
// às estrutura passadas em "values". Retorna erro
// descritivo se a validação ou conversão dos dados falhou
func (cr *CRequest) RequestOperations(
	values RequestValues,
	validations RequestValidations,
) error {
	// Ocorreu erro ao criar um uuid para o log
	// Retorna imediatamente
	if cr.err != nil {
		return cr.err
	}

	var vErr *lerror.ValueError
	var params, body []byte

	params = cr.getEncodedParams(values, validations, vErr)

	if vErr == nil {
		body = cr.getEncodedJsonBody(values, validations, vErr)
	}

	cr.log.LogRequest(params, body, cr.method, cr.resolvedPath, vErr)

	if vErr != nil {
		return echo.NewHTTPError(
			http.StatusBadRequest,
			vErr.GetTranslatedErrors(cr.log.Localizer))
	}

	return nil
}
