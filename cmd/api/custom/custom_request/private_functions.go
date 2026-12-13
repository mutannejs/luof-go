package custom_request

import (
	"encoding/json"
	"errors"
	"strings"

	"github.com/mutannejs/luof-go/pkg/lerror"
	"github.com/mutannejs/luof-go/pkg/li18n"

	"github.com/Oudwins/zog"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

var (
	JSON_BODY_ERR = &i18n.Message{
		ID: "JSON_BODY_ERR",
		Other: "the request body could not be interpreted in JSON format",
	}
	PARAMS_ERR = &i18n.Message{
		ID: "PARAMS_ERR",
		Other: "the path params could not be converted in JSON format",
	}
	VALIDATE_BODY_ERR = &i18n.Message{
		ID: "VALIDATE_BODY_ERR",
		Other: "errors occurred during the validation of the request body",
	}
	VALIDATE_PARAMS_ERR = &i18n.Message{
		ID: "VALIDATE_PARAMS_ERR",
		Other: "errors occurred during the validation of the request parameters",
	}
)

// Valida o corpo da requisição, em formato json, e os retorna
// encodado em []byte.
//
// Adiciona a vErr um registro contendo: Message [VALIDATE_BODY_ERR]
// e em Errors todos os erros de validação caso algum campo do corpo
// da requisição seja inválido; ou Messsage [JSON_BODY_ERR] se não
// foi possível validar e encodar o corpo da requisição em []byte
func (cr *CRequest) getEncodedJsonBody(
	values RequestValues, 
	validations RequestValidations,
) (
	encodedBody []byte,
	vErr *lerror.ValueError,
) {
	if values.JsonBody == nil {
		return
	}

	var bodyMap = make(map[string]any)

	bodyErr := json.NewDecoder(cr.body).Decode(&bodyMap)
	encodedBody, encodedBodyErr := json.Marshal(bodyMap)

	if bodyErr != nil || encodedBodyErr != nil {
		vErr = lerror.NewValueError()
		vErr.AppendErr(li18n.NewI18nMessage(JSON_BODY_ERR))
	} else if validations.JsonBody != nil {
		parseErrs := validations.JsonBody.Parse(bodyMap, values.JsonBody)
		vErr = cr.setValidateErr(
			parseErrs,
			li18n.NewI18nMessage(VALIDATE_BODY_ERR))
	}

	return
}

// Valida os parâmetros da requisição e os retorna em formato
// json encodado em []byte.
//
// Adiciona a vErr um registro contendo: Message [VALIDATE_PARAMS_ERR]
// e em Errors todos os erros de validação caso algum parâmetro seja
// inválido; ou Messsage [PARAMS_ERR] se não foi possível validar e
// encodar os parâmetros em []byte
func (cr *CRequest) getEncodedParams(
	values RequestValues, 
	validations RequestValidations,
) (
	encodedParams []byte,
	vErr *lerror.ValueError,
) {
	if values.Params == nil {
		return
	}

	paramsMap := cr.getPathParams()
	encodedParams, encodedParamsErr := json.Marshal(paramsMap)

	if encodedParamsErr != nil {
		vErr = lerror.NewValueError()
		vErr.AppendErr(li18n.NewI18nMessage(PARAMS_ERR))
	} else if validations.Params != nil {
		parseErrs := validations.Params.Parse(paramsMap, values.Params)
		vErr = cr.setValidateErr(
			parseErrs,
			li18n.NewI18nMessage(VALIDATE_PARAMS_ERR))
	}

	return
}

// Retorna um map dos parâmetros passados na requisição
func (cr *CRequest) getPathParams() map[string]any {
	var pathParams = make(map[string]any)

	handlerParams := strings.SplitSeq(cr.path, "/")

	for hParam := range handlerParams {
		if len(hParam) > 0 && string(hParam[0]) == ":" {
			paramName := string(hParam[1:])
			paramValue := cr.getParam(paramName)
			pathParams[paramName] = paramValue
		}
	}

	return pathParams
}

// Adiciona todos os erros de validação presentes em "parseErrs"
// em um novo MsgErrors em vErr, setando sua mensagem com "msgError"
func (cr * CRequest) setValidateErr(
	parseErrs zog.ZogIssueList,
	msgError *li18n.Message,
) (vErr *lerror.ValueError) {
	if parseErrs == nil {
		return
	}

	var errs = make([]*li18n.Message, len(parseErrs))

	for index, issue := range parseErrs {
		errs[index] = li18n.NewErrMessage(
			errors.New(strings.Join(issue.Path, ".") + ": " + issue.Message))
	}

	vErr = lerror.NewValueError()
	vErr.AppendErr(msgError, errs...)
	return
}
