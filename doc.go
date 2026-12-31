// Package ocpitokens is the root of the HTTP messages of the Tokens
// module of OCPI: the requests and the responses, with their method, URL,
// headers and body.
//
// This package has no code. Each OCPI version gets a package of its own:
// ocpi230 for OCPI 2.3.0 Edition 2, then ocpi221 and ocpi211. They do not
// import each other, so a program compiles only the versions that it uses.
package ocpitokens
