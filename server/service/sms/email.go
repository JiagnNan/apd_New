package sms

import (
	"fmt"
	"github.com/JiagnNan/apd_New/commonlib/geo"
	"github.com/JiagnNan/apd_New/commonlib/mdata"
	"github.com/JiagnNan/apd_New/commonlib/pkg/log"
	sendinblue "github.com/sendinblue/APIv3-go-library/v2/lib"
	"golang.org/x/net/context"
	"io/ioutil"
	"net/http"
	"os"
)

var brevoKey = os.Getenv("BreveKey")

// SendEmail 根据客户端 IP 选择中文或英文模板并发送验证码邮件。
func (s *SmsSvc) SendEmail(ctx context.Context, toEmail, code string) error {
	var subject, content string
	md := mdata.FromContext(ctx)
	if geo.GetCountryCode(md.ClientIp) == "CN" {
		subject = fmt.Sprintf("QY 验证码: %s", code)
		content = fmt.Sprintf(`
      <html>
      <body>
	  <p>
      您的验证码: <strong>%s</strong>
	  <br />
	  <br />
	  如果您没有请求此操作，请忽略此消息。
	  <br />
	  <br />
      <br />
      QY团队
      </p>
      </body>
      </html>
      `, code)
	} else {
		subject = fmt.Sprintf("QY verification code - %s", code)
		content = fmt.Sprintf(`
      <html>
      <body>
	  <p>
      Your verification code: <strong>%s</strong>
	  <br />
	  <br />
	  If you did not request this action, please ignore this message.
	  <br /> 
	  <br />
      <br />
      QY Team
      </p>
      </body>
      </html>
      `, code)
	}

	return s.sendEmail(ctx, toEmail, subject, content)
}

// sendEmail 通过 Brevo 发送 HTML 邮件并检查发送结果。
func (s *SmsSvc) sendEmail(ctx context.Context, toEmail, subject, content string) error {
	cfg := sendinblue.NewConfiguration()
	cfg.AddDefaultHeader("api-key", brevoKey)
	//Configure API key authorization: partner-key
	cfg.AddDefaultHeader("partner-key", brevoKey)
	sib := sendinblue.NewAPIClient(cfg)
	mailContent := sendinblue.SendSmtpEmail{
		Sender: &sendinblue.SendSmtpEmailSender{
			Email: "auth@cqycxsl.cn",
			Name:  "QY",
		},
	}
	mailContent.Subject = subject
	mailContent.HtmlContent = content

	mailContent.To = []sendinblue.SendSmtpEmailTo{
		sendinblue.SendSmtpEmailTo{
			Email: toEmail,
		},
	}

	//Unblock or resubscribe a transactional contact
	sib.TransactionalEmailsApi.SmtpBlockedContactsEmailDelete(ctx, toEmail)

	createSmtpEmail, res, err := sib.TransactionalEmailsApi.SendTransacEmail(ctx, mailContent)
	log.Infox(ctx, "SendTransacEmail返回messageId: %+v", createSmtpEmail)
	if err != nil {
		log.Errorx(ctx, "发送邮箱验证码失败err: %v", err)
		return err
	}
	if res.StatusCode != http.StatusOK && res.StatusCode != http.StatusCreated {
		body := res.Body

		var errMsg = fmt.Sprintf("发送邮件失败:%s - %v %v ", toEmail, res.StatusCode, res.Status)
		//读取数值，直到读取到错误或文件末尾
		payload, _ := ioutil.ReadAll(body)
		if payload != nil {
			errMsg += string(payload)
		}
		body.Close()
		log.Errorf(errMsg)
		return fmt.Errorf(errMsg)
	} else {
		log.Debugx(ctx, "发送邮件成功：%s", toEmail)
	}
	return nil
}
