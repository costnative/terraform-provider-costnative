# The API never returns credentials, so an import leaves credentials and secret_credentials out. Set
# them in the configuration: the next apply sends them.
terraform import costnative_connection.aws_main prv_0000000000000000000001
