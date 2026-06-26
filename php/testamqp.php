<?php
require_once __DIR__ . '/vendor/autoload.php';

use PhpAmqpLib\Connection\AMQPStreamConnection;
use PhpAmqpLib\Message\AMQPMessage;

$host = 'rabbitmq.local';
$port = 5672;
$user = 'amqpuser';
$pass = 'qwerty';
$queue = 'test';

$connection = new AMQPStreamConnection($host, $port, $user, $pass);
$channel = $connection->channel();

$channel->queue_declare($queue, false, false, false, false);

$data = 'Hello, RabbitMQ!';
$msg = new AMQPMessage($data);

$channel->basic_publish($msg, '', $queue);

echo " [x] Message sent: '$data'\n";

$channel->close();
$connection->close();

