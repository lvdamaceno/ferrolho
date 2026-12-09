#import <LocalAuthentication/LocalAuthentication.h>
#import <Security/Security.h>
#import <Foundation/Foundation.h>
#include <stdlib.h>
#include <string.h>
#include "touchid_darwin.h"

static void setErr(char *buf, int n, NSString *s) {
	snprintf(buf, n, "%s", s ? [s UTF8String] : "erro desconhecido");
}

// returns 1 on success
int tid_authenticate(const char *reason, char *errbuf, int errlen) {
	LAContext *ctx = [[LAContext alloc] init];
	NSError *e = nil;
	if (![ctx canEvaluatePolicy:LAPolicyDeviceOwnerAuthentication error:&e]) {
		setErr(errbuf, errlen, e.localizedDescription);
		return 0;
	}
	__block int ok = 0;
	__block NSString *msg = nil;
	dispatch_semaphore_t sem = dispatch_semaphore_create(0);
	[ctx evaluatePolicy:LAPolicyDeviceOwnerAuthentication
		localizedReason:[NSString stringWithUTF8String:reason]
		reply:^(BOOL success, NSError *error) {
			ok = success ? 1 : 0;
			if (!success) msg = error.localizedDescription;
			dispatch_semaphore_signal(sem);
		}];
	dispatch_semaphore_wait(sem, DISPATCH_TIME_FOREVER);
	if (!ok) setErr(errbuf, errlen, msg);
	return ok;
}

static NSMutableDictionary *query(const char *account) {
	return [@{
		(__bridge id)kSecClass: (__bridge id)kSecClassGenericPassword,
		(__bridge id)kSecAttrService: @"ferrolho-vault",
		(__bridge id)kSecAttrAccount: [NSString stringWithUTF8String:account],
	} mutableCopy];
}

int tid_store(const char *account, const char *secret, char *errbuf, int errlen) {
	NSMutableDictionary *q = query(account);
	SecItemDelete((__bridge CFDictionaryRef)q);
	q[(__bridge id)kSecValueData] = [NSData dataWithBytes:secret length:strlen(secret)];
	q[(__bridge id)kSecAttrAccessible] = (__bridge id)kSecAttrAccessibleWhenUnlockedThisDeviceOnly;
	OSStatus st = SecItemAdd((__bridge CFDictionaryRef)q, NULL);
	if (st != errSecSuccess) {
		CFStringRef m = SecCopyErrorMessageString(st, NULL);
		setErr(errbuf, errlen, (__bridge_transfer NSString *)m);
		return 0;
	}
	return 1;
}

// caller frees *out
int tid_load(const char *account, char **out, char *errbuf, int errlen) {
	NSMutableDictionary *q = query(account);
	q[(__bridge id)kSecReturnData] = @YES;
	q[(__bridge id)kSecMatchLimit] = (__bridge id)kSecMatchLimitOne;
	CFTypeRef res = NULL;
	OSStatus st = SecItemCopyMatching((__bridge CFDictionaryRef)q, &res);
	if (st != errSecSuccess) {
		CFStringRef m = SecCopyErrorMessageString(st, NULL);
		setErr(errbuf, errlen, (__bridge_transfer NSString *)m);
		return 0;
	}
	NSData *d = (__bridge_transfer NSData *)res;
	*out = malloc(d.length + 1);
	memcpy(*out, d.bytes, d.length);
	(*out)[d.length] = 0;
	return 1;
}

int tid_exists(const char *account) {
	NSMutableDictionary *q = query(account); // no data requested: never prompts
	return SecItemCopyMatching((__bridge CFDictionaryRef)q, NULL) == errSecSuccess;
}

void tid_delete(const char *account) {
	SecItemDelete((__bridge CFDictionaryRef)query(account));
}
