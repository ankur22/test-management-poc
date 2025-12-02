FROM grafana/grafana:latest

# Copy provisioning configurations
COPY provisioning/ /etc/grafana/provisioning/

# Copy dashboard JSON files
# Grafana expects dashboards in /var/lib/grafana/dashboards for provisioning
COPY dashboards/ /var/lib/grafana/dashboards/

# Expose Grafana port
EXPOSE 3000

# Note: SQLite plugin (frser-sqlite-datasource) is installed automatically
# via GF_INSTALL_PLUGINS environment variable in docker-compose.yml

