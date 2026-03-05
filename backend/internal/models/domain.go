package models

// CustomDomain stores tenant domain ownership and provisioning state.
type CustomDomain struct {
	DomainName        string  `json:"domainName" dynamodbav:"domainName"`
	WorkspaceID       string  `json:"workspaceId" dynamodbav:"workspaceId"`
	OrgID             string  `json:"orgId" dynamodbav:"orgId"`
	Status            string  `json:"status" dynamodbav:"status"`
	CertificateARN    *string `json:"certificateArn,omitempty" dynamodbav:"certificateArn,omitempty"`
	HostedZoneID      *string `json:"hostedZoneId,omitempty" dynamodbav:"hostedZoneId,omitempty"`
	ValidationName    *string `json:"validationName,omitempty" dynamodbav:"validationName,omitempty"`
	ValidationType    *string `json:"validationType,omitempty" dynamodbav:"validationType,omitempty"`
	ValidationValue   *string `json:"validationValue,omitempty" dynamodbav:"validationValue,omitempty"`
	CloudFrontTarget  *string `json:"cloudFrontTarget,omitempty" dynamodbav:"cloudFrontTarget,omitempty"`
	VerificationToken *string `json:"verificationToken,omitempty" dynamodbav:"verificationToken,omitempty"`
	CreatedAt         int64   `json:"createdAt" dynamodbav:"createdAt"`
	VerifiedAt        *int64  `json:"verifiedAt,omitempty" dynamodbav:"verifiedAt,omitempty"`
	IsActive          bool    `json:"isActive" dynamodbav:"isActive"`
}

type CreateCustomDomainRequest struct {
	DomainName   string `json:"domainName" binding:"required"`
	HostedZoneID string `json:"hostedZoneId,omitempty"`
}

type VerifyCustomDomainRequest struct {
	Token string `json:"token" binding:"required"`
}
