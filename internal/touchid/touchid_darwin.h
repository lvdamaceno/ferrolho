#ifndef TOUCHID_DARWIN_H
#define TOUCHID_DARWIN_H
int tid_authenticate(const char *reason, char *errbuf, int errlen);
int tid_store(const char *account, const char *secret, char *errbuf, int errlen);
int tid_load(const char *account, char **out, char *errbuf, int errlen);
int tid_exists(const char *account);
void tid_delete(const char *account);
#endif
