package storage

import "testing"

// A real verification email: the code sits in its own block after "verification code to
// continue:", and the subject puts words between "your" and "verification code".
const biamOTPMail = `<!doctype html><html lang="en"><head><meta charset="utf-8"></head><body style="margin:0;">
<div class="mail"><div style="padding:25px 32px;font-weight:bold;">BIAM TMS</div>
<div style="max-width:570px;padding:32px;">
<h1>Hello Kit,</h1>
<p style="margin-top: 0;">Enter this temporary verification code to continue:</p>
<div style="margin:24px 0;font-size:32px;letter-spacing:8px;">400797</div>
<p style="margin-top: 0;">This code expires in 10 minutes.</p>
<p style="margin-top: 0;">If you didn't request this code, you can safely ignore this email.</p>
<p style="margin-top: 0;">Regards,<br>BIAM TMS Team</p>
</div><div style="padding:32px;font-size:12px;">© 2026 BIAM TMS. All rights reserved.</div></div></body></html>`

func TestInboxOTPWordsBetween(t *testing.T) {
	setup("")
	defer Close()

	for _, subject := range []string{"400797 is your temporary BIAM TMS verification code", "Sign in"} {
		raw := []byte("From: a@example.com\r\nTo: b@example.com\r\nSubject: " + subject + "\r\n" +
			"Content-Type: text/html; charset=utf-8\r\n\r\n" + biamOTPMail)
		if _, err := Store(&raw, nil); err != nil {
			t.Fatal(err)
		}
	}
	list, err := List(0, 0, 10)
	if err != nil || len(list) != 2 {
		t.Fatalf("list: %+v, %v", list, err)
	}
	for _, m := range list {
		if m.OTP != "400797" {
			t.Errorf("subject %q: got OTP %q, want 400797", m.Subject, m.OTP)
		}
	}
}

func TestDetectOTPWordsBetween(t *testing.T) {
	for _, tc := range []struct{ subject, body, want string }{
		{"400797 is your temporary BIAM TMS verification code", "", "400797"},
		{"", "Enter this temporary verification code to continue:\n\n400797\n\nThis code expires in 10 minutes.", "400797"},
		{"", "Your BIAM TMS login code: 447406\n\nIt expires in 10 minutes.", "447406"},
		{"", "Use the verification code below:\n123456", "123456"},
		// still not codes
		{"", "Your verification code was sent on 12 March. Order 123456 is on its way.", ""},
		{"", "Verification code requests this month: 2026", ""},
		{"", "Your verification code expires soon. Call 12345678 for help.", ""},
		{"", "123456 is your order number, not a verification code", ""},
	} {
		if got := detectOTP(tc.subject, tc.body); got != tc.want {
			t.Errorf("subject %q, body %.80q: got %q, want %q", tc.subject, tc.body, got, tc.want)
		}
	}
}
