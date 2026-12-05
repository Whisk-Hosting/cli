package webpush

import (
	"regexp"
	"slices"
	"strings"

	"github.com/whisk-run/contract/apitypes"
)

const (
	ServiceAPNs = "apns"
	ServiceFCM  = "fcm"
)

const (
	SecretAPNsKey    = "APNS_KEY"
	SecretAPNsKeyID  = "APNS_KEY_ID"
	SecretAPNsTeamID = "APNS_TEAM_ID"
	SecretFCMAccount = "FCM_SERVICE_ACCOUNT"
)

func Secrets(service string) []string {
	switch service {
	case ServiceAPNs:
		return []string{SecretAPNsKey, SecretAPNsKeyID, SecretAPNsTeamID}
	case ServiceFCM:
		return []string{SecretFCMAccount}
	}
	return nil
}

type NativeDevice struct {
	Service string
	Token   string
	Topic   string
	Sandbox bool
}

func (d NativeDevice) Endpoint() string { return d.Service + ":" + d.Token }

var (
	apnsToken  = regexp.MustCompile(`^[0-9a-f]+$`)
	bundleID   = regexp.MustCompile(`^[A-Za-z0-9-]+(\.[A-Za-z0-9-]+)+$`)
	fcmToken   = regexp.MustCompile(`^[A-Za-z0-9_:.-]+$`)
	nativeFix  = "Send exactly one of subscription (a browser's), apns {token, topic, environment} (an Apple app's) or fcm {token} (an Android app's)."
	tokenWords = "Send the device token the app was given"
)

func Device(in apitypes.AddPushDeviceRequest) (NativeDevice, bool, *Problem) {
	browser := in.Subscription.Endpoint != "" || in.Subscription.Keys.P256DH != "" || in.Subscription.Keys.Auth != ""
	named := len(slices.Collect(func(yield func(bool) bool) {
		for _, b := range []bool{browser, in.APNs != nil, in.FCM != nil} {
			if b && !yield(b) {
				return
			}
		}
	}))
	switch {
	case named > 1:
		return NativeDevice{}, false, &Problem{Code: "PUSH_SUBSCRIPTION_INVALID", Message: "The request names more than one device.", Fix: nativeFix}
	case in.APNs != nil:
		d, p := checkAPNs(*in.APNs)
		return d, true, p
	case in.FCM != nil:
		d, p := checkFCM(*in.FCM)
		return d, true, p
	}
	return NativeDevice{}, false, nil
}

func checkAPNs(a apitypes.APNsDevice) (NativeDevice, *Problem) {
	bad := func(message, fix string) (NativeDevice, *Problem) {
		return NativeDevice{}, &Problem{Code: "PUSH_SUBSCRIPTION_INVALID", Message: message, Fix: fix}
	}
	token := strings.ToLower(strings.TrimSpace(a.Token))
	if len(token) < 64 || len(token) > 200 || len(token)%2 != 0 || !apnsToken.MatchString(token) {
		return bad("The APNs device token is not hex.", tokenWords+" in didRegisterForRemoteNotificationsWithDeviceToken as hex, each byte two characters.")
	}
	if !bundleID.MatchString(a.Topic) || len(a.Topic) > 155 {
		return bad("The APNs topic is not a bundle id.", "Send the app's bundle id as topic, such as com.example.jobs.")
	}
	switch a.Environment {
	case "", "production":
		return NativeDevice{Service: ServiceAPNs, Token: token, Topic: a.Topic}, nil
	case "sandbox":
		return NativeDevice{Service: ServiceAPNs, Token: token, Topic: a.Topic, Sandbox: true}, nil
	}
	return bad("The APNs environment is neither production nor sandbox.", "Send production for the App Store and TestFlight, sandbox for a build Xcode installed.")
}

func checkFCM(f apitypes.FCMDevice) (NativeDevice, *Problem) {
	token := strings.TrimSpace(f.Token)
	if len(token) < 100 || len(token) > 4096 || !fcmToken.MatchString(token) {
		return NativeDevice{}, &Problem{Code: "PUSH_SUBSCRIPTION_INVALID", Message: "The FCM registration token is not one.",
			Fix: tokenWords + " by FirebaseMessaging.getInstance().getToken(), as it is."}
	}
	return NativeDevice{Service: ServiceFCM, Token: token}, nil
}

func KeysMissing(service string, names []string) *Problem {
	which := map[bool]string{true: "Firebase Cloud Messaging", false: "Apple's push service"}[service == ServiceFCM]
	return &Problem{Code: "PUSH_KEYS_MISSING", Message: "The app has no key for " + which + ", so its notifications cannot be sent to this device.",
		Fix:     "Declare " + strings.Join(names, ", ") + " under secrets in whisk.yaml, deploy, and ask an owner to set them on the app's secrets page; then register the device again.",
		Details: map[string]any{"service": service, "names": names}}
}
