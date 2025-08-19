#!/bin/bash
docker build -t registry.satnusa.com/ocs-ad-elasticsearch-automation:latest .
# docker push registry.satnusa.com/ocs-ad-inventory-management:latest
docker-compose -f docker-compose.yaml down ocs-ad-elasticsearch-automation
docker-compose -f docker-compose.yaml up -d --build ocs-ad-elasticsearch-automation