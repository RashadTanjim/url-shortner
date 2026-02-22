package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/acm"
	acmtypes "github.com/aws/aws-sdk-go-v2/service/acm/types"
	"github.com/aws/aws-sdk-go-v2/service/route53"
	r53types "github.com/aws/aws-sdk-go-v2/service/route53/types"
)

// AWSCertificateAutomation provisions ACM certificates for custom domains.
type AWSCertificateAutomation struct {
	client *acm.Client
}

func NewAWSCertificateAutomation(client *acm.Client) *AWSCertificateAutomation {
	return &AWSCertificateAutomation{client: client}
}

func (a *AWSCertificateAutomation) RequestCertificate(ctx context.Context, domainName string) (string, string, string, string, error) {
	if a.client == nil {
		return "", "", "", "", fmt.Errorf("acm client is nil")
	}
	domainName = strings.TrimSpace(domainName)
	if domainName == "" {
		return "", "", "", "", fmt.Errorf("domainName is required")
	}

	requestOutput, err := a.client.RequestCertificate(ctx, &acm.RequestCertificateInput{
		DomainName:       aws.String(domainName),
		ValidationMethod: acmtypes.ValidationMethodDns,
		Options: &acmtypes.CertificateOptions{
			CertificateTransparencyLoggingPreference: acmtypes.CertificateTransparencyLoggingPreferenceEnabled,
		},
	})
	if err != nil {
		return "", "", "", "", fmt.Errorf("request certificate: %w", err)
	}
	if requestOutput.CertificateArn == nil {
		return "", "", "", "", fmt.Errorf("request certificate returned empty arn")
	}

	describeOutput, err := a.client.DescribeCertificate(ctx, &acm.DescribeCertificateInput{CertificateArn: requestOutput.CertificateArn})
	if err != nil {
		return "", "", "", "", fmt.Errorf("describe certificate: %w", err)
	}
	if describeOutput.Certificate == nil || len(describeOutput.Certificate.DomainValidationOptions) == 0 {
		return aws.ToString(requestOutput.CertificateArn), "", "", "", nil
	}

	dvo := describeOutput.Certificate.DomainValidationOptions[0]
	if dvo.ResourceRecord == nil {
		return aws.ToString(requestOutput.CertificateArn), "", "", "", nil
	}

	return aws.ToString(requestOutput.CertificateArn),
		aws.ToString(dvo.ResourceRecord.Name),
		string(dvo.ResourceRecord.Type),
		aws.ToString(dvo.ResourceRecord.Value), nil
}

// Route53Automation writes DNS records for custom domain validation and CNAME mapping.
type Route53Automation struct {
	client *route53.Client
}

func NewRoute53Automation(client *route53.Client) *Route53Automation {
	return &Route53Automation{client: client}
}

func (a *Route53Automation) UpsertRecord(ctx context.Context, hostedZoneID, recordName, recordType, recordValue string) error {
	if a.client == nil {
		return fmt.Errorf("route53 client is nil")
	}
	if strings.TrimSpace(hostedZoneID) == "" {
		return fmt.Errorf("hostedZoneID is required")
	}
	if strings.TrimSpace(recordName) == "" || strings.TrimSpace(recordType) == "" || strings.TrimSpace(recordValue) == "" {
		return fmt.Errorf("recordName, recordType, and recordValue are required")
	}

	typeValue := r53types.RRType(strings.ToUpper(strings.TrimSpace(recordType)))
	if typeValue == "" {
		typeValue = r53types.RRTypeCname
	}
	_, err := a.client.ChangeResourceRecordSets(ctx, &route53.ChangeResourceRecordSetsInput{
		HostedZoneId: aws.String(strings.TrimSpace(hostedZoneID)),
		ChangeBatch: &r53types.ChangeBatch{
			Changes: []r53types.Change{
				{
					Action: r53types.ChangeActionUpsert,
					ResourceRecordSet: &r53types.ResourceRecordSet{
						Name: aws.String(strings.TrimSpace(recordName)),
						Type: typeValue,
						TTL:  aws.Int64(300),
						ResourceRecords: []r53types.ResourceRecord{
							{Value: aws.String(strings.TrimSpace(recordValue))},
						},
					},
				},
			},
		},
	})
	if err != nil {
		return fmt.Errorf("upsert route53 record: %w", err)
	}
	return nil
}
