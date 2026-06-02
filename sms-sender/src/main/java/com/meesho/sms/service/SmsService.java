package com.meesho.sms.service;

import com.meesho.sms.dto.SmsEvent;
import com.meesho.sms.dto.SmsRequest;
import com.meesho.sms.dto.SmsResponse;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.data.redis.core.StringRedisTemplate;
import org.springframework.kafka.core.KafkaTemplate;
import org.springframework.stereotype.Service;

@Service
public class SmsService {

    private static final String BLOCKED_USERS_KEY = "blocked_users";
    private static final String KAFKA_TOPIC = "sms_events";

    @Autowired
    private StringRedisTemplate redisTemplate;

    @Autowired
    private KafkaTemplate<String, Object> kafkaTemplate;

    public SmsResponse processSms(SmsRequest request) {
        Boolean isBlocked = redisTemplate.opsForSet().isMember(BLOCKED_USERS_KEY, request.getPhoneNumber());
        if (Boolean.TRUE.equals(isBlocked)) {
            return new SmsResponse("FAILED", "User is blocked from sending SMS.");
        }

        // Mock 3P vendor call: 80% SUCCESS, 20% FAIL
        String vendorStatus = Math.random() < 0.8 ? "SUCCESS" : "FAIL";

        SmsEvent event = new SmsEvent(request.getPhoneNumber(), request.getMessage(), vendorStatus);
        kafkaTemplate.send(KAFKA_TOPIC, event);

        return new SmsResponse(vendorStatus, "SMS processed successfully.");
    }
}
