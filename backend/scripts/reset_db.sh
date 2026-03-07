#!/bin/bash

# Navigate to the project root directory where docker-compose.yml lives
cd "$(dirname "$0")/../.."

echo "Dropping and recreating the public schema in the database..."
# Execute the SQL directly inside the running database container
docker-compose exec -T db psql -U openlegend -d openlegend_tools -c "DROP SCHEMA public CASCADE; CREATE SCHEMA public;"

echo "Restarting the backend service to trigger GORM auto-migration and data seeding..."
docker-compose restart backend

echo "Waiting for backend to restart..."
sleep 2

echo "Database has been successfully reset!"
