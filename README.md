# Goat URL Shortener

Simple URL shortener for a 4-hour max challenge that can be used in production

# Recording

https://youtu.be/g8-5oxWAv3g

# Requirements

- [x] User can provide link for example google.com and have it shortened to random string
example: https://google.com -> /abcabcabc
- [] User can provide custom links that will also redirect ex. https://google.com -> /customuserurl
- [x] The shortened link will redirect user to the original website

## Other requirements
- [] Tests
- [x] Linting and formatting
- [] Use cache for the links and store them in some redis?
- [] Track each request example with some requestId (logging)
- [] Containerization
- [] Multi stade docker build
- [] Custom URL can be only created by logged in users lets assume we 
have other authentication service and it will be based on `X-User` header
- [] Gather statistics on the clicked links
- [] Rate limit
- [] Avoid single point of failures
- [x] Healthcheck endpoint
- [] API documentation

# Architecture decisions

- Shortened link must follow A-z and be 8 chars long (208_827_064_576) possibilities
- Custom user url must be > 8 chars and be A-z and can contain - and _
- Use mongo as the db
