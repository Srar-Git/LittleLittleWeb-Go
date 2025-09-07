package base

import (
	"bytes"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.uber.org/zap"
	"io/ioutil"
	"log"
	"net/http"
	"net/url"
	"strings"
)

type BasicHandler struct{}

func (h *BasicHandler) BindCustomURL(c *gin.Context, param interface{}) error {
	println("url: ", c.Request.URL)
	customValues := ParseCustomURL(c.Request.URL)
	b, _ := json.Marshal(&customValues)
	e := json.Unmarshal(b, param)
	if e != nil {
		return e
	}
	if binding.Validator == nil {
		return nil
	}
	return binding.Validator.ValidateStruct(param)
}

func (h *BasicHandler) ParamBind(c *gin.Context, param interface{}) error {
	bodyString := "none"
	bodyBytes, e := ioutil.ReadAll(c.Request.Body)
	if e == nil {
		bodyString = string(bodyBytes)
		c.Request.Body.Close()
		c.Request.Body = ioutil.NopCloser(bytes.NewBuffer(bodyBytes))
	}
	log.Default().Printf("Request info: URL: %s, Header: %s, Body: %s", c.Request.URL, c.Request.Header, bodyString)
	if c.Request.Method == "GET" {
		e = h.BindCustomURL(c, param)
	} else {
		e = c.ShouldBind(param)
	}
	if e != nil {
		return e
	}
	return nil
}

func (h *BasicHandler) ResponseHandle(c *gin.Context, data interface{}, e error) *ResponseData {
	rsp := &ResponseData{
		ErrorCode:    "",
		ErrorMessage: "",
		Success:      true,
		Data:         data,
	}

	if e != nil {
		rsp.ErrorCode = "404"
		rsp.ErrorMessage = e.Error()
		rsp.Success = false
	}
	log.Default().Printf("Response info: %s", rsp)
	return rsp
}

func buildResponseHandle(c *gin.Context, response interface{}, e error) *ResponseData {
	//requestID := common.GetRequestIDFromHeader(c)
	res := &ResponseData{}
	responseStr, _ := json.Marshal(response)
	if err := json.Unmarshal(responseStr, res); err != nil {
		log.Default().Print("unmarshal client token error.", zap.Error(err), zap.Any("response", response))
	}
	return res
}

func (h *BasicHandler) Response(c *gin.Context, data interface{}, e error) {

	rsp := h.ResponseHandle(c, data, e)
	//jsonRsp, _ := json.Marshal(rsp)

	c.JSON(http.StatusOK, rsp)
	//c.String(http.StatusOK, string(jsonRsp))
}
func (h *BasicHandler) ResponseHtml(c *gin.Context, rsp *ResponseHtmlData) {
	c.HTML(http.StatusOK, rsp.Template, rsp.Data)
	//c.String(http.StatusOK, string(jsonRsp))
}

func ParseCustomURL(u *url.URL) map[string]interface{} {
	values := u.Query()
	customValues := make(map[string]interface{})

	arrStructValues := make(map[string]map[string]map[string]string)
	structValues := make(map[string]map[string]string)

	for k, v := range values {
		if !strings.Contains(k, ".") {
			customValues[k] = v[0]
			continue
		}

		kArr := strings.Split(k, ".")
		if len(kArr) == 2 {
			key := kArr[0]
			innerKey := kArr[1]
			if _, ok := structValues[key]; !ok {
				structValues[key] = make(map[string]string)
			}
			structValues[key][innerKey] = v[0]
		}
		if len(kArr) == 3 {
			key := kArr[0]
			index := kArr[1]
			innerKey := kArr[2]
			if _, ok := arrStructValues[key]; !ok {
				arrStructValues[key] = make(map[string]map[string]string)
			}
			if _, ok := arrStructValues[key][index]; !ok {
				arrStructValues[key][index] = make(map[string]string)
			}
			arrStructValues[key][index][innerKey] = v[0]
		}
	}

	for k, v := range arrStructValues {
		tmp := make([]map[string]string, 0)
		for _, vv := range v {
			tmp = append(tmp, vv)
		}
		customValues[k] = tmp
	}

	for k, v := range structValues {
		customValues[k] = v
	}

	return customValues
}

/*
func ParseRequest(c *gin.Context, info interface{}) *common.APIError {
	decoder := schema.NewDecoder()
	decoder.IgnoreUnknownKeys(true)
	err := checkDecodeError(c, decoder.Decode(info, c.Request.URL.Query()))
	if err != nil {
		return err
	}

	if err := CheckRequestValid(info); err != nil {
		return err
	}

	if common.Config.Global.OperationLog {
		oplog.ParseRequest(c, info)
	}
	return nil
}
*/

func ParsePostRequest(c *gin.Context, info interface{}) error {
	body, err := ioutil.ReadAll(c.Request.Body)
	c.Request.Body = ioutil.NopCloser(bytes.NewBuffer(body))
	if err != nil {
		//PrintError(c, "Failed to read post request body", zap.Error(err))
		return err
	}
	err = json.Unmarshal(body, info)
	if err != nil {
		//PrintError(c, "Failed to unmarshal post request", zap.Error(err))
		return err
	}
	return nil
}
