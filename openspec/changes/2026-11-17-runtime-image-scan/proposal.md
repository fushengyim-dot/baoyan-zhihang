# Runtime image vulnerability scanning

Add a repeatable vulnerability scan to the isolated GitHub Actions verification flow for the application images and pinned runtime service images that the project actually uses. The scan will treat scanner or vulnerability-database failures as failures, and high/critical findings will block the candidate until repaired or explicitly handled under the existing security standard.
