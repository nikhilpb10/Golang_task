import org.springframework.web.bind.annotation.RestController;

@RestController
public class OrderValidationController {

    @Autowired
    private OrderValidationService validationService;

    @PostMapping("/validate-order")
    public ResponseEntity<ValidationResult> validate(@RequestBody Order order) {
        return ResponseEntity.ok(validationService.validate(order));
    }
}
