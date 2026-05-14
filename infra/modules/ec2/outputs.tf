output "instance_id" {
  value = aws_instance.main.id
}

output "public_ip" {
  value = aws_eip.ec2.public_ip
}

output "security_group_id" {
  value = aws_security_group.ec2.id
}
